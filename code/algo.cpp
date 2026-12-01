// Golden Rose Spiral. Author: Amer Karim
#include <iostream>
#include <cstdlib>
#include <string>
#include <vector>

long long ang(long long i) {
  return ((i * 13750)%36000);
}
long long isq(long long n) {
  long long r = 0;
  while ((((r + 1) * (r + 1)) <= n)) {
    r = (r + 1);
  }
  return r;
}
long long rad(long long i) {
  return isq((i * 10000));
}
std::string sectors(long long n) {
  std::vector<long long> c = std::vector<long long>((size_t)(8),0);
  long long s = 0;
  for (long long i = 1; i < (n + 1); i++) {
    long long k = (ang(i)/4500);
    c[k] = (c[k] + 1);
    s = (((s + (rad(i) * 7)) + ang(i))%1000003);
  }
  std::string o = "";
  for (long long k = 0; k < 8; k++) {
    o = ((o + std::to_string(c[k])) + " ");
  }
  return ((o + "checksum ") + std::to_string(s));
}
int main() {
  std::cout << sectors(300) << "\n";
  std::cout << sectors(800) << "\n";
  return 0;
}
