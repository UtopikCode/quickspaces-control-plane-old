FROM mcr.microsoft.com/dotnet/sdk:10.0-noble AS builder

WORKDIR /src

COPY QuickspacesControlPlane.sln .
COPY src/Quickspaces.ControlPlane.Api/ Quickspaces.ControlPlane.Api/
COPY src/Quickspaces.ControlPlane.Core/ Quickspaces.ControlPlane.Core/
COPY src/Quickspaces.ControlPlane.Infrastructure/ Quickspaces.ControlPlane.Infrastructure/
COPY src/Quickspaces.ControlPlane.Tests/ Quickspaces.ControlPlane.Tests/
COPY src/Quickspaces.ControlPlane.Integration.Tests/ Quickspaces.ControlPlane.Integration.Tests/

RUN dotnet restore QuickspacesControlPlane.sln

RUN dotnet publish src/Quickspaces.ControlPlane.Api/Quickspaces.ControlPlane.Api.csproj -c Release -o /app/publish --no-restore

FROM mcr.microsoft.com/dotnet/aspnet:10.0-noble-chiseled

WORKDIR /app

COPY --from=builder /app/publish .

EXPOSE 8080

ENV ASPNETCORE_URLS=http://+:8080
ENV ASPNETCORE_ENVIRONMENT=Production

ENTRYPOINT ["dotnet", "Quickspaces.ControlPlane.Api.dll"]
