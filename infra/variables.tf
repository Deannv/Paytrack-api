# Bootstrap
variable "aws_region" {
  description = "AWS region for deployment"
  type        = string
}

variable "environment" {
  description = "Environment name"
  type        = string
}

variable "cluster_name" {
  description = "Cluster name"
  type        = string
  default     = "paytrack"
}

variable "kubernetes_version" {
  description = "EKS Kubernetes version"
  type        = string
  default     = "1.36"
}

# Network

variable "vpc_id" {
  description = "ID of the VPC"
  type        = string
}

variable "private_subnet_ids" {
  description = "Private subnet IDs"
  type        = list(string)

  validation {
    condition     = length(var.private_subnet_ids) >= 2
    error_message = "EKS requires subnet in multiple zones!!!"
  }
}

variable "endpoint_allowed_cidrs" {
  description = "Internal CIDRs"
  type        = list(string)
  default     = []

  validation {
    condition     = !contains(var.endpoint_allowed_cidrs, "0.0.0.0/0")
    error_message = "No public endpoint access allowed!!!"
  }
}

# Access

variable "cluster_admin_role_arn" {
  description = "IAM role ARN"
  type        = string
  default     = ""
}

# Node Group

variable "node_instance_types" {
  description = "EC2 instance types for node group"
  type        = list(string)
  default     = ["t3.medium"]
}

variable "node_desired_size" {
  type    = number
  default = 2
}

variable "node_min_size" {
  type    = number
  default = 2
}

variable "node_max_size" {
  type    = number
  default = 4
}

variable "node_disk_size_gb" {
  description = "Remember it's in GB"
  default     = 30
}

variable "tags" {
  description = "Extra tags"
  type        = map(string)
  default     = {}
}
