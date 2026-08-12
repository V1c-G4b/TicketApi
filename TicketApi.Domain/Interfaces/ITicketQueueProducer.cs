namespace TicketApi.Domain.Interfaces;

public interface ITicketQueueProducer
{
    Task PublishPurchaseIntentAsync(TicketPurchaseIntent intent, CancellationToken cancellationToken);
}