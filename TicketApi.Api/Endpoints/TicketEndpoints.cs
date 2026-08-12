using TicketApi.Api.Dtos;
using TicketApi.Application.Exceptions;
using TicketApi.Application.UseCases.PurchaseTicket;

namespace TicketApi.Api.Endpoints;

public static class TicketEndpoints
{
    public static IEndpointRouteBuilder MapTicketEndpoints(this IEndpointRouteBuilder app)
    {
        var group = app.MapGroup("/tickets").WithTags("Tickets");

        group.MapPost("/purchase", PurchaseAsync)
            .WithName("PurchaseTicket")
            .WithOpenApi()
            .Produces<PurchaseTicketOutput>(StatusCodes.Status202Accepted)
            .ProducesValidationProblem()
            .ProducesProblem(StatusCodes.Status409Conflict);

        return app;
    }

    private static async Task<IResult> PurchaseAsync(
        PurchaseRequestDto request,
        IPurchaseTicketUseCase useCase,
        CancellationToken cancellationToken)
    {
        var errors = Validate(request);
        if (errors.Count > 0)
        {
            return Results.ValidationProblem(errors);
        }

        var input = new PurchaseTicketInput(request.EventId, request.UserId, request.SeatId);

        try
        {
            var output = await useCase.ExecuteAsync(input, cancellationToken);
            return Results.Accepted($"/tickets/purchase/{output.PurchaseId}", output);
        }
        catch (SeatAlreadyLockedException ex)
        {
            return Results.Problem(
                title: "Assento indisponível",
                detail: ex.Message,
                statusCode: StatusCodes.Status409Conflict);
        }
    }

    private static Dictionary<string, string[]> Validate(PurchaseRequestDto request)
    {
        var errors = new Dictionary<string, string[]>();

        if (request.EventId == Guid.Empty)
        {
            errors[nameof(request.EventId)] = ["EventId é obrigatório."];
        }

        if (request.UserId == Guid.Empty)
        {
            errors[nameof(request.UserId)] = ["UserId é obrigatório."];
        }

        if (request.SeatId == Guid.Empty)
        {
            errors[nameof(request.SeatId)] = ["SeatId é obrigatório."];
        }

        return errors;
    }
}
