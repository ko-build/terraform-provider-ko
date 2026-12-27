# Terraform Provider for `ko`

🚨 **This is a work in progress.** 🚨

https://registry.terraform.io/providers/ko-build/ko

## Usage

This provides a `ko_build` resource that will build the referenced Go application specified by the `importpath`, push an image to the configured container repository, and make the image's reference available to other Terraform resources.

```
provider "ko" {}

resource "ko_build" "example" {
  importpath = "github.com/ko-build/terraform-provider-ko/cmd/test"
}
```

See provider examples:

- [Google Cloud Run](./provider-examples/cloudrun/README.md)
- [AWS Lambda](./provider-examples/lambda/README.md)
- [AWS ECS](./provider-examples/ecs/README.md)
- [AWS App Runner](./provider-examples/apprunner/README.md)
- [AWS Lightsail](./provider-examples/lightsail/README.md)
- [fly.io](./provider-examples/fly.io/README.md)
- [Kubernetes](./provider-examples/kubernetes/README.md)
- [HashiCorp Nomad](./provider-examples/nomad/README.md)

The image will be rebuilt every time it's _referenced_, and will only report as having changed if the image that was built was different since the last time the image resource was read.

This means that `terraform plan` will rebuild all referenced images, but only show diffs if rebuilds resulted in new images since last time the plan was made.

### Ignoring version control changes

Go embeds version control information, such as the commit, in the binaries it builds. This means every new commit results in a new image, even if nothing that goes into the image changed.

To avoid redeploying in that case, set `ignore_buildvcs_changes`:

```
resource "ko_build" "example" {
  importpath              = "github.com/ko-build/terraform-provider-ko/cmd/test"
  ignore_buildvcs_changes = true
}
```

The image still includes the version control information. It describes the commit the image was built from, which can be older than the current commit.
