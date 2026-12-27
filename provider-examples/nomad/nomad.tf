terraform {
  required_providers {
    nomad = {
      source = "hashicorp/nomad"
    }
    ko = {
      source = "ko-build/ko"
    }
  }
}

// See https://registry.terraform.io/providers/hashicorp/nomad/latest/docs
provider "nomad" {}

provider "ko" {}

resource "ko_build" "example" {
  importpath = "github.com/ko-build/terraform-provider-ko/cmd/test"
}

resource "nomad_job" "example" {
  jobspec = <<-EOT
    job "tf-ko-example" {
      group "example" {
        network {
          port "http" {
            to = 8080
          }
        }

        task "server" {
          driver = "docker"

          config {
            image = "${ko_build.example.image_ref}"
            ports = ["http"]
          }

          resources {
            cpu    = 100
            memory = 256
          }
        }
      }
    }
  EOT
}
