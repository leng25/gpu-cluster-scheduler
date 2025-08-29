NVCC = nvcc
CXX = g++
TARGET = cuda_worker

all: $(TARGET)

$(TARGET): main.o kernel.o
	$(NVCC) -o $(TARGET) main.o kernel.o

main.o: main.cpp
	$(CXX) -c main.cpp

kernel.o: kernel.cu
	$(NVCC) -c kernel.cu

clean:
	rm -f *.o $(TARGET)
