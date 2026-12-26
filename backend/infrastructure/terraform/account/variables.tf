variable "aws_account_id" {
  description = "Account to prepare. Terraform refuses to run against any other."
  type        = string

  validation {
    condition     = can(regex("^[0-9]{12}$", var.aws_account_id))
    error_message = "aws_account_id must contain 12 digits."
  }
}

variable "region" {
  description = "AWS region of the environments."
  type        = string
}

variable "monthly_budget_usd" {
  description = "Monthly spending of the account, in US dollars, that triggers the budget alerts."
  type        = number
}

variable "budget_email" {
  description = "Address that receives the budget alerts."
  type        = string
}

variable "transaction_search_enabled" {
  description = "Store every trace of this account and region in CloudWatch Logs. The OTLP traces of the services need it."
  type        = bool
  default     = true
}
