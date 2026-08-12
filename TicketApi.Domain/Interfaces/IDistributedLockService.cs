namespace TicketApi.Domain.Interfaces;

public interface IDistributedLockService
{
    Task<string?> AcquireLockAsync(Guid seatId, TimeSpan ttl);
    Task<bool> ReleaseLockAsync(Guid seatId, string lockToken);
}
