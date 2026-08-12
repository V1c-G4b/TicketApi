namespace TicketApi.Api.Dtos;

public record PurchaseRequestDto(
    Guid EventId,
    Guid UserId,
    Guid SeatId);
