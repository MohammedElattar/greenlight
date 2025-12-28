FROM postgres:16

RUN apt-get update \
 && apt-get install -y vim \
 && rm -rf /var/lib/apt/lists/*

# Set environment variables
ENV POSTGRES_DB=greenlight
ENV POSTGRES_USER=root
ENV POSTGRES_PASSWORD=12345678

# Expose PostgreSQL port
EXPOSE 5432
