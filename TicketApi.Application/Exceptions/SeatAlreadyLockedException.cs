namespace TicketApi.Application.Exceptions;

public class SeatAlreadyLockedException : Exception
{
    public Guid SeatId { get; }

    public SeatAlreadyLockedException(Guid seatId)
        : base($"Seat {seatId} is already locked by another purchase.")
    {
        SeatId = seatId;
    }
}
