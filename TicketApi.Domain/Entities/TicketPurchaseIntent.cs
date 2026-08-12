namespace TicketApi.Domain;

public class TicketPurchaseIntent
{
    public Guid PurchaseId { get; private set; }
    public Guid EventId { get; private set; }
    public Guid UserId { get; private set; }
    public Guid SeatId { get; private set; }
    public DateTime RequestedAt { get; private set; }

    public TicketPurchaseIntent(
        Guid purchaseId,
        Guid eventId,
        Guid userId,
        Guid seatId)
    {
        PurchaseId = purchaseId;
        EventId = eventId;
        UserId = userId;
        SeatId = seatId;
        RequestedAt = DateTime.UtcNow;
    }
}