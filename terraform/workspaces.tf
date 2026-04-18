# terraform/workspaces.tf
# Terraform Workspaces for environment separation
# 
# Usage:
#   terraform workspace new dev      # Create dev workspace
#   terraform workspace new prod     # Create prod workspace  
#   terraform workspace select dev   # Switch to dev
#   terraform apply -var-file="dev.tfvars"
#
# Workspaces isolate state automatically. Each workspace has its own state file.
