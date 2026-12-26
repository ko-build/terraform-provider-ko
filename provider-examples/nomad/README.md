# Example: Deploying to HashiCorp Nomad

This example uses the [`nomad`](https://registry.terraform.io/providers/hashicorp/nomad/latest/docs) provider and its [`nomad_job`](https://registry.terraform.io/providers/hashicorp/nomad/latest/docs/resources/job) resource.

To start, set up a Nomad cluster whose clients have the [Docker task driver](https://developer.hashicorp.com/nomad/docs/drivers/docker) and can pull from your container registry.

Set `NOMAD_ADDR` to the address of your cluster (default `http://127.0.0.1:4646`), and `KO_DOCKER_REPO` to the repository to push the image to.

Then `terraform init` to install the necessary providers.

Then `terraform apply` to build and deploy the example app to Nomad.

When complete, your job will be named `tf-ko-example`.

To clean up created resources, `terraform destroy`.
