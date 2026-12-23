terraform {
  required_version = ">= 1.7, < 2.0"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }
}

provider "aws" {
  region = "eu-north-1"
}

variable "ami_id" {
  description = "AMI ID for the lab instance"
  type        = string
}

resource "aws_vpc" "lab" {
  cidr_block = "10.10.0.0/16"

  tags = {
    Name = "devsecops-lab10"
  }
}
resource "aws_default_security_group" "lab" {
  vpc_id = aws_vpc.lab.id

  ingress = []
  egress  = []

  tags = {
    Name = "devsecops-lab10-default-deny"
  }
}
resource "aws_subnet" "lab" {
  vpc_id     = aws_vpc.lab.id
  cidr_block = "10.10.1.0/24"

  tags = {
    Name = "devsecops-lab10-subnet"
  }
}
resource "aws_security_group" "lab" {
  name        = "devsecops-lab10-sg"
  description = "Lab security group"
  vpc_id      = aws_vpc.lab.id

  ingress = []
  egress  = []
}

resource "aws_instance" "lab" {
  ami           = var.ami_id
  instance_type = "t3.micro"

  subnet_id = aws_subnet.lab.id

  vpc_security_group_ids = [
    aws_security_group.lab.id
  ]

  associate_public_ip_address = false

  metadata_options {
    http_endpoint = "enabled"
    http_tokens   = "required"
  }
  root_block_device {
    encrypted = true
  }
  tags = {
    Name = "devsecops-lab10-instance"
  }
}
