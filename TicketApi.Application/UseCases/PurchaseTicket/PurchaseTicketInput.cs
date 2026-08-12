namespace TicketApi.Application.UseCases.PurchaseTicket;

public record PurchaseTicketInput(
    Guid EventId,
    Guid UserId,
    Guid SeatId);
