module "web" {
  source = "./modules/amplify"

  app_name       = "${var.project}-${var.environment}"
  repository_url = "https://github.com/sandbox-kit/directory"
  tags           = { Service = "web" }

  # No root_directory: the build runs from the repository root, where the pnpm lock file is.
  # Run Vite directly: Nx needs Go for the @nx-go/nx-go plugin.
  build_config = {
    install_command  = "pnpm install --frozen-lockfile"
    build_command    = "pnpm --filter @directory/web exec vite build"
    output_directory = "dist/apps/web"
  }
}
