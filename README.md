<!-- ak-author -->
<p align="center">
  <a href="https://eng-amer-karim.vercel.app"><img src="author.png" width="88" height="88" alt="Eng. Amer Karim"></a><br>
  <a href="https://eng-amer-karim.vercel.app"><b>Eng. Amer Karim</b> — Senior 2027 · One Day or Day One</a>
</p>

---

# Golden Rose Spiral

A flower of seeds placed by the golden angle, growing forever.

An endless HTML5 canvas page (JavaScript): it keeps cycling through examples by itself, accepts your own input, saves it in localStorage, and pauses when the tab is hidden. `?warm=N` pre-runs N frames.

The algorithm is written once and shipped in five languages in `code/` (Python, C++, Go, Java, JavaScript). `bash code/run_all.sh` runs all five and checks that they print identical output. GitHub Actions runs the same check on every push.

## What the algorithm does
Seed i sits at angle i*137.5 degrees (kept in integer hundredths of a degree) and radius proportional to sqrt(i), found by integer square root. The program counts seeds in eight sectors and prints a checksum so every language agrees.

Built with JavaScript, HTML5 Canvas, Python, C++, Go, Java, GitHub Actions. Author: Amer Karim.
