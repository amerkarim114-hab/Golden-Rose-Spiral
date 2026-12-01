// Golden Rose Spiral. Author: Amer Karim
function ang(i) {
  return ((i * 13750)%36000);
}
function isq(n) {
  let r = 0;
  while ((((r + 1) * (r + 1)) <= n)) {
    r = (r + 1);
  }
  return r;
}
function rad(i) {
  return isq((i * 10000));
}
function sectors(n) {
  let c = new Array(8).fill(0);
  let s = 0;
  for (let i = 1; i < (n + 1); i++) {
    let k = Math.floor(ang(i)/4500);
    c[k] = (c[k] + 1);
    s = (((s + (rad(i) * 7)) + ang(i))%1000003);
  }
  let o = "";
  for (let k = 0; k < 8; k++) {
    o = ((o + String(c[k])) + " ");
  }
  return ((o + "checksum ") + String(s));
}
function main() {
  console.log(sectors(300));
  console.log(sectors(800));
}
main();
