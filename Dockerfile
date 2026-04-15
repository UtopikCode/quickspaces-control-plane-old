FROM mcr.microsoft.com/dotnet/sdk:10.0-noble AS builder

WORKDIR /src

COPY QuickspacesControlPlane.sln .
COPY Quickspaces.ControlPlane.Api/ Quickspaces.ControlPlane.Api/
COPY Quickspaces.ControlPlane.Core/ Quickspaces.ControlPlane.Core/
COPY Quickspaces.ControlPlane.Infrastructure/ Quickspaces.ControlPlane.Infrastructure/
COPY Quickspaces.ControlPlane.Tests/ Quickspaces.ControlPlane.Tests/
COPY Quickspaces.ControlPlane.Integration.Tests/ Quickspaces.ControlPlane.Integration.Tests/

RUN dotnet restore QuickspacesControlPlane.sln

RUN dotnet publish Quickspaces.ControlPlane.Api/Quickspaces.ControlPlane.Api.csproj -c Release -o /app/publish --no-restore

FROM mcr.microsoft.com/dotnet/aspnet:10.0-noble-chiseled

# RUN apt-get update && apt-get install -y \
#     ca-certificates \
#     && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /app/publish .

EXPOSE 8080

ENV ASPNETCORE_URLS=http://+:8080
ENV ASPNETCORE_ENVIRONMENT=Production

ENTRYPOINT ["dotnet", "Quickspaces.ControlPlane.Api.dll"]
