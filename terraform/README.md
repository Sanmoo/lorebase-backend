# Shared Infrastructure

Terraform workspaces for managing shared infrastructure across environments.

## Workspaces

```bash
# Create workspaces
terraform workspace new dev
terraform workspace new prod

# List workspaces
terraform workspace list

# Select workspace
terraform workspace select dev
```

## Usage

```bash
# Development
terraform workspace select dev
terraform plan -var-file="dev.tfvars"
terraform apply -var-file="dev.tfvars"

# Production
terraform workspace select prod
terraform plan -var-file="prod.tfvars"
terraform apply -var-file="prod.tfvars"
```

## Resources Created

- **SNS Topic**: For alarm notifications
- **CloudWatch Alarms**:
  - Lambda Error Rate (> 5 errors in 5 min)
  - Lambda Duration (p99 > 5 seconds)
  - Lambda Throttles
  - DynamoDB Read Throttling
  - DynamoDB Write Throttling

## Email Alerts

Set `alert_email` in tfvars to receive SNS notifications.
