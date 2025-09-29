#!/bin/sh

# Build the Docker image
docker build -f build/Dockerfile.static -t ja4-builder .

# Create bin directory if it doesn't exist
mkdir -p bin

# Create a temporary container from the builder stage to extract the binary
# Since the final image is scratch-based, we need to extract from the builder stage
docker run --name temp_ja4_builder ja4-builder sh -c "sleep 1" 2>/dev/null || true

# Copy the binary from the container to local bin directory
if ! docker cp temp_ja4_builder:/ja4-linux-amd64 ./bin/ja4-linux-amd64 2>/dev/null; then
    # If direct copy doesn't work, use an alternative image that can export the binary
    echo "Creating export image for binary extraction..."
    docker build -f build/Dockerfile.export -t ja4-exporter . >/dev/null 2>&1
    docker run --rm -v $(pwd)/bin:/output ja4-exporter cp /ja4-linux-amd64 /output/
fi

# Remove the temporary container
docker rm -f temp_ja4_builder >/dev/null 2>&1 || true

# Fix permissions to match the user running the script
if command -v sudo >/dev/null 2>&1; then
    sudo chown $(id -u):$(id -g) bin/ja4-linux-amd64 2>/dev/null || {
        echo "Warning: Could not change file ownership automatically."
        echo "You may need to run: sudo chown $(id -u):$(id -g) bin/ja4-linux-amd64"
        echo "Or consider using Docker with your user permissions."
    }
else
    echo "Warning: sudo command not available to change file ownership."
    echo "You may need to run: sudo chown $(id -u):$(id -g) bin/ja4-linux-amd64"
fi