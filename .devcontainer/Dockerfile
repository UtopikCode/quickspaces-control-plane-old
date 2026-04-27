FROM mcr.microsoft.com/devcontainers/dotnet:10.0-noble

WORKDIR /workspaces/quickspaces-control-plane

COPY Quickspaces.ControlPlane.sln .
COPY src/ src/
COPY tests/ tests/

RUN dotnet tool install --global dotnet-ef --version 10.0.5
RUN dotnet restore Quickspaces.ControlPlane.sln
