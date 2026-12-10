variable "aws_region" {
  description = "AWS region used by LocalStack"
  type        = string
  default     = "eu-central-1"
}

variable "aws_access_key" {
  description = "LocalStack AWS access key"
  type        = string
  sensitive   = true
}

variable "aws_secret_key" {
  description = "LocalStack AWS secret key"
  type        = string
  sensitive   = true
}

variable "localstack_endpoint" {
  description = "LocalStack S3 endpoint"
  type        = string
  default     = "http://192.168.0.240:4566"
}

variable "bucket_name" {
  description = "Name of the S3 bucket"
  type        = string
  default     = "cloud-platform-lab-storage"
}