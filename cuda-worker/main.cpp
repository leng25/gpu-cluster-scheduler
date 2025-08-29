#include <iostream>
#include <vector>
#include <numeric> // For std::iota
#include <sstream>
#include <string>

// Declare the host-side function that launches the CUDA kernel
extern "C" void launch_add_kernel(int *a, int *b, int *c, int n);

int main(int argc, char* argv[]) {
    std::cout << "CUDA Worker: Starting up..." << std::endl;

    if (argc < 3) {
        std::cerr << "Usage: " << argv[0] << " <comma_separated_list_a> <comma_separated_list_b>" << std::endl;
        return 1;
    }

    std::vector<int> a_host;
    std::vector<int> b_host;

    // Parse input list A
    std::stringstream ss_a(argv[1]);
    std::string segment;
    while(std::getline(ss_a, segment, ',')) {
        a_host.push_back(std::stoi(segment));
    }

    // Parse input list B
    std::stringstream ss_b(argv[2]);
    while(std::getline(ss_b, segment, ',')) {
        b_host.push_back(std::stoi(segment));
    }

    if (a_host.size() != b_host.size()) {
        std::cerr << "Error: Input lists must have the same size." << std::endl;
        return 1;
    }

    const int N = a_host.size();
    std::vector<int> c_host(N); // To store results

    // Call the host-side function to launch the CUDA kernel
    launch_add_kernel(a_host.data(), b_host.data(), c_host.data(), N);

    // Print the results to stdout
    for (int i = 0; i < N; ++i) {
        std::cout << c_host[i] << (i == N - 1 ? "" : ",");
    }
    std::cout << std::endl;

    return 0;
}
