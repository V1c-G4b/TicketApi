using TicketApi.Application.Exceptions;
using TicketApi.Domain;
using TicketApi.Domain.Interfaces;

namespace TicketApi.Application.UseCases.PurchaseTicket;

public class PurchaseTicketUseCase : IPurchaseTicketUseCase
{
    private static readonly TimeSpan LockTimeout = TimeSpan.FromSeconds(30);

    private readonly IDistributedLockService _lockService;
    private readonly ITicketQueueProducer _queueProducer;

    public PurchaseTicketUseCase(IDistributedLockService lockService, ITicketQueueProducer queueProducer)
    {
        _lockService = lockService;
        _queueProducer = queueProducer;
    }


    public async Task<PurchaseTicketOutput> ExecuteAsync(PurchaseTicketInput input, CancellationToken cancellationToken)
    {
        string? lockToken = await _lockService.AcquireLockAsync(input.SeatId, LockTimeout);

        if (lockToken is null)
        {
            throw new SeatAlreadyLockedException(input.SeatId);
        }

        var purchaseIntent = new TicketPurchaseIntent(
            purchaseId: Guid.NewGuid(),
            eventId: input.EventId,
            userId: input.UserId,
            seatId: input.SeatId
        );

        try
        {
            await _queueProducer.PublishPurchaseIntentAsync(purchaseIntent, cancellationToken);
        }
        catch
        {
            // A intenção nunca chegou na fila: ninguém vai processar nem liberar o assento
            // depois. Libera agora em vez de deixar o assento preso até o TTL expirar.
            await _lockService.ReleaseLockAsync(input.SeatId, lockToken);
            throw;
        }

        return new PurchaseTicketOutput(
            PurchaseId: purchaseIntent.PurchaseId,
            Status: PurchaseStatus.PendingProcessing,
            Message: "Sua solicitação de compra foi recebida e está sendo processada."
            );
    }
}
