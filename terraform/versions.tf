terraform {
  required_version = ">= 1.5"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }

  # State local por enquanto: o arquivo terraform.tfstate fica na maquina de
  # quem aplica e nao vai pro git (ver .gitignore). Quando mais de uma pessoa
  # ou um CI for aplicar, mover pra um backend S3 com lock.
}

provider "aws" {
  region = var.aws_region

  default_tags {
    tags = {
      Project   = "money-savior"
      ManagedBy = "terraform"
    }
  }
}
