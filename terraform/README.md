# Infraestrutura (Terraform)

Tudo que o bot precisa na AWS, descrito em codigo: a tabela DynamoDB com o
indice por periodo, a Lambda do webhook, a URL publica dela, as permissoes
minimas e o grupo de logs. Nada e criado na mao no console.

## Como aplicar

Pre-requisitos: Terraform >= 1.5, Go, credenciais da AWS configuradas
(`aws configure`) e o zip da Lambda gerado.

```bash
# 1. Gera o function.zip na raiz do repo
make build-lambda

# 2. Preenche os segredos (esse arquivo nao vai pro git)
cp terraform/terraform.tfvars.example terraform/terraform.tfvars
# edite terraform/terraform.tfvars

# 3. Ve o que seria criado, sem criar nada
make tf-plan

# 4. Cria de verdade
make tf-apply
```

No fim, o `apply` mostra a `function_url` e o comando de `setWebhook` pra
apontar o Telegram pra funcao nova. So rode esse comando na virada: enquanto
o bot antigo estiver no ar, o webhook continua nele.

## Decisoes que valem saber

- **Nomes novos, producao antiga intacta.** A tabela e `money-savior-expenses`
  e a funcao e `money-savior-webhook`. Aplicar isso nao mexe no que esta
  rodando hoje; a virada e um passo separado, depois da migracao dos dados.
- **Function URL sem auth da AWS.** Quem protege o endpoint e o secret do
  Telegram conferido no codigo. API Gateway cortaria o fluxo de audio nos 30s.
- **Permissao minima.** A Lambda so faz `PutItem` e `Query` na tabela e no
  indice. Quando o delete entrar, a permissao cresce junto, no mesmo PR.
- **Tabela protegida.** `prevent_destroy` e backup continuo (PITR) ligados.
  Apagar a tabela exige tirar o bloco de proposito.
- **State local.** O `terraform.tfstate` fica na maquina de quem aplica, fora
  do git. Se um dia o CI ou outra pessoa for aplicar, o state vai pra um
  bucket S3 com lock antes.
- **Segredos fora do git.** Token, chave da Groq e secret do webhook entram
  pelo `terraform.tfvars`, que o `.gitignore` bloqueia. Eles aparecem no
  state local e nas variaveis de ambiente da Lambda, entao trate os dois
  como segredo.
