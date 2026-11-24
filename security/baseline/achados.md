Alvo: Redis do TicketApi, porta 6379, sem senha e publicado em todas as interfaces.
Como eu entraria: Varredura em portas abertas, indentificando portas padrões e conectaria direto, sem credencial.
O que consigo: Consigo apagar todas as travas liberando as compras duplicadas; Consigo travar todos os assentos, garantindo que ninguem consiga reservar nada.
Como fecharia: Add user e senha ao banco de redis e verificaria em logs os locais de acesso, para sempre garantir que sou eu que estou logando. E não deixaria o acesso visivel

Alvo: RabbitMQ do TicketApi, portas 5672 (AMQP) e 15672 (painel web), credencial padrão guest/guest, publicadas para fora
Como eu entraria: Novamente faria uma varredura de portas abertas e indentificaria padrões de rabbitMQ. Entraria com a credencial padrão guest/guest, sem precisar quebrar nada
O que consigo: Consumir mensagens antes de chegar no worker, o cliente acha que comprou, mas a compra nunca é gravada, informações dos dados enviados para as filas; Publicar compras de forma direta sem passar por validação de API;
Como fecharia: Trocar o guest/guest por uma senha forte vinda de secret, e fechar as portas 5672 e 15672 para fora e adicionaria logs de verificação para tentativas de acesso.

Alvo: porta 2112 do worker (Go), /metrics, HTTP/1 publicada para a rede
Como eu entraria: Varredura em portas abertas, indentificando portas padrões e conectaria direto, sem credencial.
O que consigo:Verificação de metricas passadas para identificação de endpoints e informações; Derrubar worker parando o processamento da fila. (Informações continuam sendo acumuladas na fila, mas não são lidas)
Como fecharia: Fechar as portas 2112 e fixar a versão no build.


Alvo: POST /tickets/purchase do TicketApi (campo UserId no corpo)
Como eu entraria: Com base nos achados anteriores, nas metricas ou no rabbitMQ eu buscaria os dados de clientes que estão fazendo compras e aguardando em fila para então buscar um userID recente e então fazer a mudança da request para uma compra minha.
O que consigo: Compra registrada no nome dela, barrada por limite de ingressos, cobrança indevida. OWASP API Top 10 (BOLA).
Como fecharia: Recuperar info do UserID diretamente do JWT do lado do servidor e fazer a verificação de assinatura para garantir que não tenha tido mudanças.
