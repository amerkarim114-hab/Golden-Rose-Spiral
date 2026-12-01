// Golden Rose Spiral. Author: Amer Karim
public class Main {
static long[] fillj(long[] a, long v) { java.util.Arrays.fill(a, v); return a; }
static long ang(long i) {
  return ((i * 13750L)%36000L);
}
static long isq(long n) {
  long r = 0L;
  while ((((r + 1L) * (r + 1L)) <= n)) {
    r = (r + 1L);
  }
  return r;
}
static long rad(long i) {
  return isq((i * 10000L));
}
static String sectors(long n) {
  long[] c = fillj(new long[(int)(8L)], 0L);
  long s = 0L;
  for (long i = 1L; i < (n + 1L); i++) {
    long k = (ang(i)/4500L);
    c[(int)(k)] = (c[(int)(k)] + 1L);
    s = (((s + (rad(i) * 7L)) + ang(i))%1000003L);
  }
  String o = "";
  for (long k = 0; k < 8L; k++) {
    o = ((o + String.valueOf(c[(int)(k)])) + " ");
  }
  return ((o + "checksum ") + String.valueOf(s));
}
public static void main(String[] args) {
  System.out.println(sectors(300L));
  System.out.println(sectors(800L));
}
}
