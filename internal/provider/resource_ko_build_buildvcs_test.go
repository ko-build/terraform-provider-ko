package provider

import (
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccResourceKoBuild_IgnoreBuildVCSChanges(t *testing.T) {
	// Setup a local registry and have tests push to that.
	srv := httptest.NewServer(registry.New())
	defer srv.Close()
	parts := strings.Split(srv.URL, ":")
	url := fmt.Sprintf("localhost:%s/test", parts[len(parts)-1])

	// setup creates a Go module in a new git repo, and returns its directory.
	setup := func(t *testing.T) string {
		t.Helper()
		t.Setenv("KO_DOCKER_REPO", url)
		dir := t.TempDir()
		writeFile(t, dir, "go.mod", "module example.com/app\n\ngo 1.24\n")
		writeFile(t, dir, "main.go", "package main\n\nfunc main() { println(\"one\") }\n")
		git(t, dir, "init", "-q")
		commit(t, dir)
		return dir
	}
	config := func(dir string, ignore bool) string {
		return fmt.Sprintf(`
		resource "ko_build" "foo" {
			importpath              = "example.com/app"
			working_dir             = %q
			ignore_buildvcs_changes = %t
		}
		`, dir, ignore)
	}

	t.Run("enabled", func(t *testing.T) {
		dir := setup(t)
		cfg := config(dir, true)
		var first string
		resource.Test(t, resource.TestCase{
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{{
				Config: cfg,
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr("ko_build.foo", "digest_without_buildvcs", regexp.MustCompile("^sha256:")),
					func(s *terraform.State) error {
						a := s.RootModule().Resources["ko_build.foo"].Primary.Attributes
						first = a["image_ref"]
						// The published image must be the one with VCS information.
						if strings.HasSuffix(first, "@"+a["digest_without_buildvcs"]) {
							return fmt.Errorf("image_ref %s was built without VCS information", first)
						}
						return nil
					},
				),
			}, {
				// A new commit without code changes is not a diff.
				PreConfig: func() { commit(t, dir) },
				Config:    cfg,
				PlanOnly:  true,
			}, {
				// Applying doesn't change the image either.
				Config: cfg,
				Check: resource.TestCheckResourceAttrWith("ko_build.foo", "image_ref", func(got string) error {
					if got != first {
						return fmt.Errorf("image_ref changed: got %s, want %s", got, first)
					}
					return nil
				}),
			}, {
				// A code change is a diff.
				PreConfig: func() {
					writeFile(t, dir, "main.go", "package main\n\nfunc main() { println(\"two\") }\n")
					commit(t, dir)
				},
				Config: cfg,
				Check: resource.TestCheckResourceAttrWith("ko_build.foo", "image_ref", func(got string) error {
					if got == first {
						return fmt.Errorf("image_ref did not change after a code change: %s", got)
					}
					return nil
				}),
			}, {
				// Publishing to another repo is a diff.
				PreConfig:          func() { t.Setenv("KO_DOCKER_REPO", url+"/other") },
				Config:             cfg,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			}},
		})
	})

	t.Run("disabled", func(t *testing.T) {
		dir := setup(t)
		cfg := config(dir, false)
		resource.Test(t, resource.TestCase{
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{{
				Config: cfg,
				Check:  resource.TestCheckResourceAttr("ko_build.foo", "digest_without_buildvcs", ""),
			}, {
				PreConfig:          func() { commit(t, dir) },
				Config:             cfg,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			}},
		})
	})
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func commit(t *testing.T, dir string) {
	t.Helper()
	git(t, dir, "add", "-A")
	git(t, dir, "-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false",
		"commit", "-q", "--allow-empty", "-m", "test")
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
