FROM mcr.microsoft.com/dotnet/aspnet:8.0 AS base
USER $APP_UID
WORKDIR /app
EXPOSE 8080

FROM mcr.microsoft.com/dotnet/sdk:8.0 AS build
ARG BUILD_CONFIGURATION=Release
WORKDIR /src
COPY ["TicketApi.Api/TicketApi.Api.csproj", "TicketApi.Api/"]
COPY ["TicketApi.Application/TicketApi.Application.csproj", "TicketApi.Application/"]
COPY ["TicketApi.Domain/TicketApi.Domain.csproj", "TicketApi.Domain/"]
COPY ["TicketApi.Infrastructure/TicketApi.Infrastructure.csproj", "TicketApi.Infrastructure/"]
RUN dotnet restore "TicketApi.Api/TicketApi.Api.csproj"
COPY . .
RUN dotnet publish "TicketApi.Api/TicketApi.Api.csproj" \
    -c $BUILD_CONFIGURATION -o /app/publish /p:UseAppHost=false

FROM base AS final
WORKDIR /app
COPY --from=build /app/publish .
ENTRYPOINT ["dotnet", "TicketApi.Api.dll"]
