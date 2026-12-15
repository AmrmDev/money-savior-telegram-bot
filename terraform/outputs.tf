output "function_url" {
  description = "URL publica do webhook. E ela que vai no setWebhook do Telegram."
  value       = aws_lambda_function_url.webhook.function_url
}

output "function_name" {
  description = "Nome da funcao Lambda."
  value       = aws_lambda_function.webhook.function_name
}

output "table_name" {
  description = "Nome da tabela DynamoDB."
  value       = aws_dynamodb_table.expenses.name
}

output "set_webhook_command" {
  description = "Comando pra apontar o Telegram pra essa funcao. Troque <TOKEN> e <SECRET> pelos valores reais, sem commitar nenhum dos dois."
  value       = "curl \"https://api.telegram.org/bot<TOKEN>/setWebhook\" -d \"url=${aws_lambda_function_url.webhook.function_url}\" -d \"secret_token=<SECRET>\""
}
