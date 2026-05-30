# stage 1
FROM python:3.11-slim AS builder
WORKDIR /build

# copy the list of package we need
COPY requirements.txt .

# Install packages into a hidden folder inside /root/.local
# --user installs packages isolatedly, --no-cache-dir keeps it clean
RUN pip install --no-cache-dir --user -r requirements.txt


# stage 2
FROM python:3.11-slim AS runner

WORKDIR /app

# Copy ONLY the installed third-party libraries from Stage 1
COPY --from=builder /root/.local /root/.local


# Copy our actual application code
COPY app.py .

# Crucial Step: Add the copied python libraries to the machine's path
ENV PATH=/root/.local/bin:$PATH

EXPOSE 8000

CMD ["uvicorn", "app:app", "--host", "0.0.0.0", "--port", "8000"]
