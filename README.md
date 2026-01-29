# Worker Pool – Números Primos

Este projeto demonstra um **worker pool** em Go que processa uma lista de números e indica se cada valor é primo. Os trabalhos são enviados para um canal de jobs e distribuídos entre múltiplos workers concorrentes, que produzem resultados em um canal de saída. O fluxo principal cria o gerenciador, inicia os workers, envia os jobs e exibe os resultados na saída padrão.
