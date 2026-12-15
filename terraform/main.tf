# Tabela dos gastos. As chaves sao as que o codigo espera:
# user_id (numero) + expense_id (texto), e o indice por periodo
# user_id-created_at-index, usado na /consulta.
resource "aws_dynamodb_table" "expenses" {
  name         = var.table_name
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "user_id"
  range_key    = "expense_id"

  attribute {
    name = "user_id"
    type = "N"
  }

  attribute {
    name = "expense_id"
    type = "S"
  }

  attribute {
    name = "created_at"
    type = "S"
  }

  global_secondary_index {
    name            = "user_id-created_at-index"
    hash_key        = "user_id"
    range_key       = "created_at"
    projection_type = "ALL"
  }

  point_in_time_recovery {
    enabled = true
  }

  # Os gastos sao o dado que importa aqui. Pra apagar a tabela de verdade,
  # tem que tirar esse bloco antes, de proposito.
  lifecycle {
    prevent_destroy = true
  }
}

# Identidade da Lambda. Ela so pode gravar e consultar gastos, nada alem.
resource "aws_iam_role" "lambda" {
  name = "${var.function_name}-role"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Action    = "sts:AssumeRole"
      Principal = { Service = "lambda.amazonaws.com" }
    }]
  })
}

resource "aws_iam_role_policy" "dynamodb" {
  name = "${var.function_name}-dynamodb"
  role = aws_iam_role.lambda.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Action = [
        "dynamodb:PutItem",
        "dynamodb:Query",
      ]
      Resource = [
        aws_dynamodb_table.expenses.arn,
        "${aws_dynamodb_table.expenses.arn}/index/*",
      ]
    }]
  })
}

resource "aws_iam_role_policy_attachment" "logs" {
  role       = aws_iam_role.lambda.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

resource "aws_cloudwatch_log_group" "lambda" {
  name              = "/aws/lambda/${var.function_name}"
  retention_in_days = var.log_retention_days
}

resource "aws_lambda_function" "webhook" {
  function_name = var.function_name
  role          = aws_iam_role.lambda.arn

  filename         = var.lambda_package_path
  source_code_hash = fileexists(var.lambda_package_path) ? filebase64sha256(var.lambda_package_path) : null

  runtime       = "provided.al2023"
  handler       = "bootstrap"
  architectures = ["arm64"]
  memory_size   = var.lambda_memory_mb
  timeout       = var.lambda_timeout_seconds

  environment {
    variables = {
      TELEGRAM_BOT_TOKEN      = var.telegram_bot_token
      GROQ_API_KEY            = var.groq_api_key
      TELEGRAM_WEBHOOK_SECRET = var.telegram_webhook_secret
      TABLE_NAME              = aws_dynamodb_table.expenses.name
      ALLOWED_USER_ID         = var.allowed_user_id
      LOG_LEVEL               = var.log_level
    }
  }

  depends_on = [
    aws_iam_role_policy_attachment.logs,
    aws_cloudwatch_log_group.lambda,
  ]
}

# URL publica da funcao, sem auth da AWS: quem protege e o secret que o
# Telegram manda no header e o codigo confere. Function URL em vez de API
# Gateway porque o fluxo de audio pode passar dos 30s que o gateway corta.
resource "aws_lambda_function_url" "webhook" {
  function_name      = aws_lambda_function.webhook.function_name
  authorization_type = "NONE"
}
