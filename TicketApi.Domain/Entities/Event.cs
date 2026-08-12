namespace TicketApi.Domain;

public class Event
{
    public Guid Id { get; private set; }
    public string Name { get; private set; }
    public DateTime Date { get; private set; }
    public int TotalSeats { get; private set; }
}