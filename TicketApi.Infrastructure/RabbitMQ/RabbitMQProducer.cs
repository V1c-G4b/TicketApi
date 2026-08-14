using System.Text;
using System.Text.Json;
using RabbitMQ.Client;
using TicketApi.Domain;
using TicketApi.Domain.Interfaces;

namespace TicketApi.Infrastructure.RabbitMQ;

public class RabbitMqProducer : ITicketQueueProducer
{
    private readonly IConnectionFactory _connectionFactory;

    private const string QueueName = "ticket-purchase-queue";
    private const string DeadLetterExchange = "ticket-purchase-dlx";
    private const string DeadLetterRoutingKey = "ticket-purchase-dead";
    private const string DeadLetterQueueName = QueueName + ".dlq";

    private static readonly Dictionary<string, object?> QueueArguments = new()
    {
        ["x-dead-letter-exchange"] = DeadLetterExchange,
        ["x-dead-letter-routing-key"] = DeadLetterRoutingKey
    };

    public RabbitMqProducer(IConnectionFactory connectionFactory)
    {
        _connectionFactory = connectionFactory;
    }

    public async Task PublishPurchaseIntentAsync(TicketPurchaseIntent intent, CancellationToken cancellationToken)
    {
        await using var connection = await _connectionFactory.CreateConnectionAsync(cancellationToken);
        await using var channel = await connection.CreateChannelAsync(cancellationToken: cancellationToken);

        await channel.ExchangeDeclareAsync(
            exchange: DeadLetterExchange,
            type: ExchangeType.Direct,
            durable: true,
            autoDelete: false,
            arguments: null,
            cancellationToken: cancellationToken
        );

        await channel.QueueDeclareAsync(
            queue: DeadLetterQueueName,
            durable: true,
            exclusive: false,
            autoDelete: false,
            arguments: null,
            cancellationToken: cancellationToken
        );

        await channel.QueueBindAsync(
            queue: DeadLetterQueueName,
            exchange: DeadLetterExchange,
            routingKey: DeadLetterRoutingKey,
            arguments: null,
            cancellationToken: cancellationToken
        );

        await channel.QueueDeclareAsync(
            queue: QueueName,
            durable: true,
            exclusive: false,
            autoDelete: false,
            arguments: QueueArguments,
            cancellationToken: cancellationToken
        );

        var messageJson = JsonSerializer.Serialize(intent);
        var body = Encoding.UTF8.GetBytes(messageJson);

        var properties = new BasicProperties
        {
            Persistent = true
        };
        
        await channel.BasicPublishAsync(
            exchange: string.Empty,
            routingKey: QueueName,
            mandatory: true,
            basicProperties: properties,
            body: body,
            cancellationToken: cancellationToken);
    }
}