# Desafio Rate Limiter

Este projeto é uma implementação de um Rate Limiter (Limitador de Taxa) em Go, desenvolvido como parte de um desafio de engenharia de software. O objetivo é controlar o tráfego de requisições para um serviço web, aplicando limites configuráveis baseados em Endereço IP ou Token de Acesso (API Key).

## 1. Objetivo

Desenvolver um rate limiter em Go que possa ser configurado para limitar o número máximo de requisições por segundo com base em um endereço IP específico ou em um token de acesso.

## 2. Features

- **Limitação por IP:** Restringe o número de requisições de um único endereço IP.
- **Limitação por Token:** Restringe o número de requisições com base em um token `API_KEY` enviado no cabeçalho HTTP.
- **Prioridade de Token:** As regras de limite por Token se sobrepõem às regras por IP.
- **Armazenamento em Redis:** Utiliza o Redis (v7+) para persistir a contagem de requisições e o estado de bloqueio de forma atômica e com expiração (TTL).
- **Design Pattern (Strategy):** A lógica de armazenamento é desacoplada da lógica de negócio através de uma interface (`Storage`), permitindo que o Redis seja trocado por outro banco de dados no futuro.
- **Middleware HTTP:** A lógica é implementada como um middleware, separada do _handler_ da aplicação principal.
- **Configuração Flexível:** Todos os limites (máximo de requisições, tempo de bloqueio) são configurados via variáveis de ambiente (`.env`).
- **Resposta Padronizada:** Retorna `HTTP 429 (Too Many Requests)` quando o limite é excedido.

## 3. Configuração

Para rodar o projeto, siga os passos abaixo:

1. Clone o repositório para o seu ambiente local:
   ```sh
   git clone https://github.com/lucasmoraes2/rate-limit-challenge.git
   ```
2. Abra um terminal na raiz do projeto.

3. Execute o seguinte comando para iniciar a aplicação
   ```sh
   docker-compose up --build
   ```
