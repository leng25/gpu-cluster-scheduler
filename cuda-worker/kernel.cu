#include <stdio.h>
#include <cuda_runtime.h>

// Simple CUDA kernel for vector addition
__global__ void add(int *a, int *b, int *c, int n) {
    int index = blockIdx.x * blockDim.x + threadIdx.x;
    if (index < n) {
        c[index] = a[index] + b[index];
    }
}

// Host-side function to launch the CUDA kernel
extern "C" void launch_add_kernel(int *a_host, int *b_host, int *c_host, int n) {
    int *a_dev, *b_dev, *c_dev;
    size_t size = n * sizeof(int);

    // Allocate device memory
    cudaMalloc((void**)&a_dev, size);
    cudaMalloc((void**)&b_dev, size);
    cudaMalloc((void**)&c_dev, size);

    // Copy data from host to device
    cudaMemcpy(a_dev, a_host, size, cudaMemcpyHostToDevice);
    cudaMemcpy(b_dev, b_host, size, cudaMemcpyHostToDevice);

    // Define block and grid dimensions
    int blockSize = 256;
    int numBlocks = (n + blockSize - 1) / blockSize;

    // Launch the kernel
    add<<<numBlocks, blockSize>>>(a_dev, b_dev, c_dev, n);

    // Copy results from device to host
    cudaMemcpy(c_dev, c_host, size, cudaMemcpyDeviceToHost);

    // Free device memory
    cudaFree(a_dev);
    cudaFree(b_dev);
    cudaFree(c_dev);

    printf("CUDA add kernel launched and results copied back.\n");
}
