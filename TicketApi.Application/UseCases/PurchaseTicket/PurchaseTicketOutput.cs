using TicketApi.Domain;

namespace TicketApi.Application.UseCases.PurchaseTicket;

public record PurchaseTicketOutput(
    Guid PurchaseId,
    PurchaseStatus Status,
    string Message);
