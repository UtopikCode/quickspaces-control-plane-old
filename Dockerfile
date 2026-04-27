# Build stage
FROM mcr.microsoft.com/dotnet/sdk:10.0-noble AS builder

WORKDIR /src

COPY Quickspaces.ControlPlane.sln .
COPY src/ src/
COPY tests/ tests/
COPY nuget.config ./

RUN --mount=type=secret,id=github_token \
    bash -lc 'export GITHUB_TOKEN="$(cat /run/secrets/github_token)" && \
    dotnet restore ./QuickSpaces.Runner.Api/QuickSpaces.Runner.Api.csproj --configfile nuget.config'

RUN dotnet publish src/Quickspaces.ControlPlane.Api/Quickspaces.ControlPlane.Api.csproj -c Release -o /app/publish /p:UseAppHost=false

# Runtime stage
FROM mcr.microsoft.com/dotnet/aspnet:10.0-noble-chiseled

WORKDIR /app

COPY --from=builder /app/publish .

EXPOSE 80

ENV ASPNETCORE_URLS=http://+:80
ENV ASPNETCORE_ENVIRONMENT=Production

ENTRYPOINT ["dotnet", "Quickspaces.ControlPlane.Api.dll"]
