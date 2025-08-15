# Agar.go

Simples jogo multiplayer que fiz usando Go para o servidor e Rust para o cliente. O cliente é meio fraco e com alguns hacks.

Antes de rodar o servidor com `go run .` na pasta `server`, dê um `make protobuf` ou manualmente digite o comando que está lá. Para isso você vai ter que instalar o protobuf em seu computador junto com o suporte a Go.

Pontos que podem ser melhorados:

 - Fazer o cliente rodar na Web com WebAssembly;
 - Adicionar um limite de jogadores no servidor e, caso ele seja excedido, criar uma nova sala;
 - Adicionar mais testes;
 - Impedir ataques DDoS.

Deixando claro que não é porque eu coloquei esses pontos que eu vou cumprir, mas é um "talvez".

O projeto está licensiado sobre a Licensa MIT -- sim, eu gosto de licensas restritivas, mas como é um projeto menor e com menos "único", decidi usar uma licensa permissiva.