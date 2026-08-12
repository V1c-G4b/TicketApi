using StackExchange.Redis;
using TicketApi.Domain.Interfaces;

namespace TicketApi.Infrastructure.Redis;

public class RedisLockService : IDistributedLockService
{
    private readonly IDatabase _redisDb;

    public RedisLockService(IConnectionMultiplexer redis)
    {
        _redisDb = redis.GetDatabase();
    }

    public async Task<string?> AcquireLockAsync(Guid seatId, TimeSpan ttl)
    {
        string lockToken = Guid.NewGuid().ToString();

        bool acquired = await _redisDb.LockTakeAsync(LockKey(seatId), lockToken, ttl);

        return acquired ? lockToken : null;
    }

    public Task<bool> ReleaseLockAsync(Guid seatId, string lockToken)
    {
        return _redisDb.LockReleaseAsync(LockKey(seatId), lockToken);
    }

    private static string LockKey(Guid seatId) => $"lock:seat:{seatId}";
}
