provider "aws" {
  region = var.aws_region

  default_tags {
    tags = merge(
      {
        Project     = "paytrack"
        Environment = var.environment
        ManagedBy   = "terraform"
      },
      var.tags
    )
  }
}
