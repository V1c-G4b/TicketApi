using System.Text;
using System.Text.Json;
using RabbitMQ.Client;
using StackExchange.Redis;
using TicketApi.Domain;
using TicketApi.Domain.Interfaces;

namespace TicketApi.Infrastructure.RabbitMQ;

public class RabbitMqProducer : ITicketQueueProducer
{
    private readonly IConnectionFactory _connectionFactory;
    private const string QueueName = "ticket-purchase-queue";

    public RabbitMqProducer(IConnectionFactory connectionFactory)
    {
        _connectionFactory = connectionFactory;
    }
    
    public async Task PublishPurchaseIntentAsync(TicketPurchaseIntent intent, CancellationToken cancellationToken)
    {
        using var connection = await _connectionFactory.CreateConnectionAsync(cancellationToken);
        using var channel = await connection.CreateChannelAsync(cancellationToken: cancellationToken);

        await channel.QueueDeclareAsync(
            queue: QueueName,
            durable: true,
            exclusive: false,
            autoDelete: false,
            arguments: null,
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