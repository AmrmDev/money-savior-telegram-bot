variable "aws_region" {
  description = "Regiao da AWS onde tudo e criado."
  type        = string
  default     = "us-east-1"
}

variable "table_name" {
  description = "Nome da tabela DynamoDB dos gastos."
  type        = string
  default     = "money-savior-expenses"
}

variable "function_name" {
  description = "Nome da funcao Lambda do webhook."
  type        = string
  default     = "money-savior-webhook"
}

variable "lambda_package_path" {
  description = "Caminho do zip com o binario bootstrap (make build-lambda gera na raiz do repo)."
  type        = string
  default     = "../function.zip"
}

variable "lambda_memory_mb" {
  description = "Memoria da Lambda. O grafico PNG e o audio pedem um pouco mais que o minimo."
  type        = number
  default     = 512
}

variable "lambda_timeout_seconds" {
  description = "Timeout da Lambda. O fluxo de audio pode levar ate 40s, entao fica folgado."
  type        = number
  default     = 60
}

variable "log_retention_days" {
  description = "Dias de retencao dos logs no CloudWatch."
  type        = number
  default     = 14
}

variable "telegram_bot_token" {
  description = "Token do bot, criado no @BotFather."
  type        = string
  sensitive   = true
}

variable "groq_api_key" {
  description = "Chave da API da Groq, pra transcricao e interpretacao dos audios."
  type        = string
  sensitive   = true
}

variable "telegram_webhook_secret" {
  description = "Secret registrado no setWebhook e conferido em toda chamada do Telegram."
  type        = string
  sensitive   = true

  validation {
    condition     = length(var.telegram_webhook_secret) >= 16
    error_message = "Use um secret com pelo menos 16 caracteres."
  }
}

variable "allowed_user_id" {
  description = "Se preenchido, so esse usuario do Telegram e atendido. Vazio atende qualquer um."
  type        = string
  default     = ""
}

variable "log_level" {
  description = "Nivel de log do bot: debug, info, warn ou error."
  type        = string
  default     = "info"
}
