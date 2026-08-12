namespace TicketApi.Application.UseCases.PurchaseTicket;

public interface IPurchaseTicketUseCase
{
    Task<PurchaseTicketOutput> ExecuteAsync(PurchaseTicketInput input, CancellationToken cancellationToken);
}