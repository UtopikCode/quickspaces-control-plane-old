# Build stage
FROM mcr.microsoft.com/dotnet/sdk:10.0-noble AS builder

WORKDIR /src

COPY Quickspaces.ControlPlane.sln ./
COPY nuget.config ./
COPY src/ src/
COPY tests/ tests/

RUN --mount=type=secret,id=github_token,env=GITHUB_TOKEN \
    dotnet restore Quickspaces.ControlPlane.sln \
        --configfile nuget.config'

RUN dotnet publish src/Quickspaces.ControlPlane.Api/Quickspaces.ControlPlane.Api.csproj \
        -c Release \
        -o /app/publish \
        --no-restore \
        /p:UseAppHost=false

# Runtime stage
FROM mcr.microsoft.com/dotnet/aspnet:10.0-noble-chiseled

WORKDIR /app

COPY --from=builder /app/publish .

EXPOSE 80

ENV ASPNETCORE_URLS=http://+:80
ENV ASPNETCORE_ENVIRONMENT=Production

ENTRYPOINT ["dotnet", "Quickspaces.ControlPlane.Api.dll"]
