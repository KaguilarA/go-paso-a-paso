# ES: Ejecuta las lecciones en procesos separados y comprueba sus guías.
# EN: Run lessons in separate processes and check their guides.
from pathlib import Path
import json, os, re, subprocess, sys
os.environ["PYTHONIOENCODING"] = "utf-8"
ROOT = Path(__file__).resolve().parents[1]
lessons = json.loads((ROOT / "lessons.json").read_text(encoding="utf-8"))
for lesson in lessons:
    command = lesson["command"].split()
    if command[0] == "python":
        command[0] = sys.executable
    result = subprocess.run(command, cwd=ROOT, input="1\n4\n" if lesson["slug"] == "areas" else "", text=True, capture_output=True, encoding="utf-8", timeout=90)
    if result.returncode:
        raise SystemExit(result.stderr)
    if lesson["slug"] == "areas" and "16.00 m²" not in result.stdout:
        raise SystemExit("Incorrect area output")
    print(lesson["folder"] + ": OK", flush=True)
for folder in (ROOT / "example").iterdir():
    if list(folder.glob("test_*.py")):
        subprocess.run([sys.executable, "-m", "unittest", "discover", "-s", str(folder), "-v"], cwd=ROOT, check=True)
for doc in ROOT.rglob("*.md"):
    if ".git" in doc.parts or ".venv" in doc.parts:
        continue
    for link in re.findall(r"\]\(([^)]+)\)", re.sub(r"```.*?```", "", doc.read_text(encoding="utf-8"), flags=re.S)):
        if "://" not in link and not link.startswith("#") and not (doc.parent / link.split("#")[0]).exists():
            raise SystemExit(f"Broken link: {doc}: {link}")
print("All lessons, tests, and local Markdown links verified.")
