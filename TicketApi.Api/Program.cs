using RabbitMQ.Client;
using StackExchange.Redis;
using TicketApi.Api.Endpoints;
using TicketApi.Application.UseCases.PurchaseTicket;
using TicketApi.Domain.Interfaces;
using TicketApi.Infrastructure.RabbitMQ;
using TicketApi.Infrastructure.Redis;
using Prometheus;

var builder = WebApplication.CreateBuilder(args);

builder.Services.AddEndpointsApiExplorer();
builder.Services.AddSwaggerGen();

builder.Services.AddScoped<IPurchaseTicketUseCase, PurchaseTicketUseCase>();

//REDIS
string redisConnectionString =builder.Configuration.GetConnectionString("Redis") ?? "localhost:6379";
builder.Services.AddSingleton<IConnectionMultiplexer>(ConnectionMultiplexer.Connect(redisConnectionString));
builder.Services.AddScoped<IDistributedLockService, RedisLockService>();
//RABBITMQ
builder.Services.AddSingleton<IConnectionFactory>(sp => new ConnectionFactory
{
    HostName = builder.Configuration["RabbitMQ:Host"] ?? "localhost",
});
builder.Services.AddScoped<ITicketQueueProducer, RabbitMqProducer>();

var app = builder.Build();

// Configure the HTTP request pipeline.
if (app.Environment.IsDevelopment())
{
    app.UseSwagger();
    app.UseSwaggerUI();
}

app.UseHttpsRedirection();

app.UseHttpMetrics();

app.MapMetrics();

app.MapTicketEndpoints();

app.Run();
