namespace TicketApi.Domain;

public class Seat
{
    public Guid Id { get; private set; }
    public Guid EventId { get; private set; }
    public String Code { get; private set; }
    public Status Status { get; private set; }
}

public enum Status
{
    Available,
    Reserved,
    Sold
}