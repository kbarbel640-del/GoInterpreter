#!/usr/bin/env python3
"""
gointerpreter_screenshot.py — Screenshot- und OCR-Modul für GoInterpreter.

Dieses Modul wird vom LLM über run_python importiert und verwendet.
Es bietet Funktionen für Screenshots, Texterkennung (OCR) und Textsuche
in Screenshots.

Voraussetzungen (müssen im System installiert sein):
  pip install pyautogui pillow pytesseract   # oder easyocr

Erweiterbarkeit:
  Neue Analyse-Funktionen werden als eigenständige Funktionen in diesem
  Modul ergänzt und im System-Prompt dokumentiert. Das Modul-Interface
  bleibt dabei stabil.

Usage (vom LLM generiert):
  import sys; sys.path.insert(0, "/opt/GoInterpreter")
  from gointerpreter_screenshot import take_screenshot, analyze_screenshot
  path = take_screenshot("mein.png")
  result = analyze_screenshot(path, search="Fehler")
  print(result)
"""

import os
import sys
import subprocess
from pathlib import Path

# ---------------------------------------------------------------------------
# Hilfsfunktionen: Verfügbarkeit prüfen
# ---------------------------------------------------------------------------

_HAS_PYAUTOGUI = None
_HAS_PYTESSERACT = None
_HAS_EASYOCR = None
_HAS_PIL = None


def _check_pyautogui():
    global _HAS_PYAUTOGUI
    if _HAS_PYAUTOGUI is not None:
        return _HAS_PYAUTOGUI
    try:
        import pyautogui  # noqa: F401
        _HAS_PYAUTOGUI = True
    except ImportError:
        _HAS_PYAUTOGUI = False
    return _HAS_PYAUTOGUI


def _check_pytesseract():
    global _HAS_PYTESSERACT
    if _HAS_PYTESSERACT is not None:
        return _HAS_PYTESSERACT
    try:
        import pytesseract  # noqa: F401
        _HAS_PYTESSERACT = True
    except ImportError:
        _HAS_PYTESSERACT = False
    return _HAS_PYTESSERACT


def _check_easyocr():
    global _HAS_EASYOCR
    if _HAS_EASYOCR is not None:
        return _HAS_EASYOCR
    try:
        import easyocr  # noqa: F401
        _HAS_EASYOCR = True
    except ImportError:
        _HAS_EASYOCR = False
    return _HAS_EASYOCR


def _check_pil():
    global _HAS_PIL
    if _HAS_PIL is not None:
        return _HAS_PIL
    try:
        from PIL import Image  # noqa: F401
        _HAS_PIL = True
    except ImportError:
        _HAS_PIL = False
    return _HAS_PIL


def _resolve_path(path: str) -> str:
    """Wandelt relative Pfade in absolute um (bezogen auf CWD)."""
    p = Path(path)
    if not p.is_absolute():
        p = Path.cwd() / p
    return str(p.resolve())


# ---------------------------------------------------------------------------
# Dependency Checking & Installation
# ---------------------------------------------------------------------------

def check_dependencies() -> dict:
    """
    Prueft alle benoetigten Abhaengigkeiten fuer Screenshot + OCR.

    Returns:
        Dict mit Struktur::

            {
                "all_ok": bool,
                "pip_missing": [str, ...],     # fehlende Python-Pakete
                "system_missing": [str, ...],  # fehlende System-Pakete
                "binary_missing": [str, ...],  # fehlende System-Binaere
                "details": str,                # menschenlesbare Zusammenfassung
            }
    """
    result = {
        "all_ok": True,
        "pip_missing": [],
        "system_missing": [],
        "binary_missing": [],
        "details": "",
    }

    # --- Python-Pakete ---
    if not _check_pil():
        result["pip_missing"].append("pillow")
    if not _check_pyautogui():
        result["pip_missing"].append("pyautogui")
    if not _check_pytesseract():
        result["pip_missing"].append("pytesseract")

    # --- System-Binaere ---
    for binary in ["tesseract"]:
        if not _check_binary(binary):
            result["binary_missing"].append(binary)

    # --- System-Pakete (apt) ---
    if "tesseract" in result["binary_missing"]:
        result["system_missing"].append("tesseract-ocr")
        # Deutsche Sprache fuer OCR
        result["system_missing"].append("tesseract-ocr-deu")

    # --- Zusammenfassung ---
    parts = []
    if result["pip_missing"]:
        parts.append(
            "Python-Pakete: " + ", ".join(result["pip_missing"])
            + " (pip install " + " ".join(result["pip_missing"]) + ")"
        )
    if result["system_missing"]:
        parts.append(
            "System-Pakete: " + ", ".join(result["system_missing"])
            + " (sudo apt install " + " ".join(result["system_missing"]) + ")"
        )
    if result["binary_missing"]:
        parts.append(
            "Binaere: " + ", ".join(result["binary_missing"])
        )

    result["all_ok"] = not (result["pip_missing"] or result["system_missing"]
                            or result["binary_missing"])
    result["details"] = ("Alle Abhaengigkeiten vorhanden."
                         if result["all_ok"]
                         else "Fehlende Abhaengigkeiten:\n" + "\n".join(parts))
    return result


def _check_binary(name: str) -> bool:
    """Prueft, ob ein System-Binaer im PATH existiert."""
    try:
        result = subprocess.run(
            ["which", name],
            capture_output=True,
            check=False,
            timeout=5,
        )
        return result.returncode == 0
    except Exception:
        return False


def install_missing(report: dict = None) -> dict:
    """
    Installiert fehlende Abhaengigkeiten.
    Wenn kein Report uebergeben wird, wird vorher check_dependencies() gerufen.

    Args:
        report: Dict von check_dependencies() oder None.

    Returns:
        Dict mit Installations-Ergebnis::

            {
                "success": bool,
                "installed_pip": [str, ...],
                "installed_system": [str, ...],
                "errors": [str, ...],
            }
    """
    if report is None:
        report = check_dependencies()

    result = {
        "success": True,
        "installed_pip": [],
        "installed_system": [],
        "errors": [],
    }

    # 1) System-Pakete via apt (sudo)
    if report.get("system_missing"):
        pkg_list = list(dict.fromkeys(report["system_missing"]))  # unique, Reihenfolge erhalten
        try:
            subprocess.run(
                ["sudo", "apt", "install", "-y"] + pkg_list,
                check=True,
                capture_output=True,
                timeout=120,
            )
            result["installed_system"] = pkg_list
        except subprocess.CalledProcessError as e:
            result["success"] = False
            result["errors"].append(
                f"apt install fehlgeschlagen: {e.stderr.decode()}"
            )
        except Exception as e:
            result["success"] = False
            result["errors"].append(f"apt install Fehler: {e}")

    # 2) Python-Pakete via pip (--break-system-packages fuer Debian-Umgebungen)
    if report.get("pip_missing"):
        for pkg in report["pip_missing"]:
            try:
                # Zuerst versuchen mit --user, Fallback mit --break-system-packages
                try:
                    subprocess.run(
                        [sys.executable, "-m", "pip", "install", "--user", pkg],
                        check=True,
                        capture_output=True,
                        timeout=60,
                    )
                except subprocess.CalledProcessError:
                    subprocess.run(
                        [sys.executable, "-m", "pip", "install",
                         "--break-system-packages", pkg],
                        check=True,
                        capture_output=True,
                        timeout=60,
                    )
                result["installed_pip"].append(pkg)
            except subprocess.CalledProcessError as e:
                result["success"] = False
                result["errors"].append(
                    f"pip install {pkg} fehlgeschlagen: {e.stderr.decode()}"
                )
            except Exception as e:
                result["success"] = False
                result["errors"].append(f"pip install {pkg} Fehler: {e}")

    # Nach Installation die Caches zurücksetzen, damit _check_* erneut prüft
    global _HAS_PYAUTOGUI, _HAS_PYTESSERACT, _HAS_EASYOCR, _HAS_PIL
    _HAS_PYAUTOGUI = None
    _HAS_PYTESSERACT = None
    _HAS_EASYOCR = None
    _HAS_PIL = None

    return result


def ensure_dependencies() -> dict:
    """
    check_dependencies() + ggf. install_missing() in einem Aufruf.
    Gibt ein Dict mit Status und Details zurueck.
    """
    report = check_dependencies()
    if report["all_ok"]:
        return {"status": "ok", "details": "Alle Abhaengigkeiten vorhanden."}

    install_result = install_missing(report)
    if install_result["success"]:
        # Nochmal prüfen ob wirklich alles da ist
        final = check_dependencies()
        if final["all_ok"]:
            return {"status": "installed", "details": install_result}
        else:
            return {"status": "partial", "details": {
                "install": install_result,
                "remaining": final,
            }}
    else:
        return {"status": "failed", "details": install_result}


# ---------------------------------------------------------------------------
# 1. Screenshot
# ---------------------------------------------------------------------------

def take_screenshot(path: str = "screenshot.png") -> str:
    """
    Erstellt einen Screenshot und speichert ihn unter `path`.
    Gibt den absoluten Pfad zur Datei zurück.

    Raises:
        RuntimeError: wenn pyautogui nicht installiert ist oder der
                      Screenshot fehlschlägt.
    """
    if not _check_pyautogui():
        raise RuntimeError(
            "pyautogui ist nicht installiert. "
            "Installiere es mit: pip install pyautogui"
        )
    if not _check_pil():
        raise RuntimeError(
            "Pillow (PIL) ist nicht installiert. "
            "Installiere es mit: pip install pillow"
        )

    abs_path = _resolve_path(path)

    # Sicherstellen, dass das Zielverzeichnis existiert
    os.makedirs(os.path.dirname(abs_path) or ".", exist_ok=True)

    try:
        import pyautogui
        screenshot = pyautogui.screenshot()
        screenshot.save(abs_path)
    except Exception as e:
        raise RuntimeError(f"Screenshot fehlgeschlagen: {e}") from e

    return abs_path


# ---------------------------------------------------------------------------
# 2. OCR — Texterkennung
# ---------------------------------------------------------------------------

def ocr_image(path: str, engine: str = "pytesseract") -> str:
    """
    Führt OCR auf einem Bild durch und gibt den erkannten Text zurück.

    Args:
        path:   Pfad zur Bilddatei.
        engine: "pytesseract" (Default) oder "easyocr".

    Returns:
        Erkannter Text als String.

    Raises:
        FileNotFoundError: wenn die Bilddatei nicht existiert.
        RuntimeError:      wenn die OCR-Bibliothek nicht installiert ist
                           oder OCR fehlschlägt.
    """
    abs_path = _resolve_path(path)
    if not os.path.isfile(abs_path):
        raise FileNotFoundError(f"Datei nicht gefunden: {abs_path}")

    if not _check_pil():
        raise RuntimeError(
            "Pillow (PIL) ist nicht installiert. "
            "Installiere es mit: pip install pillow"
        )

    if engine == "pytesseract":
        return _ocr_pytesseract(abs_path)
    elif engine == "easyocr":
        return _ocr_easyocr(abs_path)
    else:
        raise ValueError(f"Unbekannte OCR-Engine: {engine}. "
                         f"Verfügbar: pytesseract, easyocr")


def _ocr_pytesseract(path: str) -> str:
    """OCR mit pytesseract."""
    if not _check_pytesseract():
        raise RuntimeError(
            "pytesseract ist nicht installiert. "
            "Installiere es mit: pip install pytesseract\n"
            "Zusätzlich muss tesseract-ocr im System installiert sein:\n"
            "  Ubuntu/Debian: sudo apt install tesseract-ocr\n"
            "  macOS: brew install tesseract\n"
            "  Windows: https://github.com/UB-Mannheim/tesseract/wiki"
        )
    try:
        import pytesseract
        from PIL import Image
        img = Image.open(path)
        text = pytesseract.image_to_string(img, lang="deu+eng")
        return text.strip()
    except Exception as e:
        raise RuntimeError(f"OCR mit pytesseract fehlgeschlagen: {e}") from e


def _ocr_easyocr(path: str) -> str:
    """OCR mit easyocr (mehrsprachig, GPU-fähig)."""
    if not _check_easyocr():
        raise RuntimeError(
            "easyocr ist nicht installiert. "
            "Installiere es mit: pip install easyocr"
        )
    try:
        import easyocr
        reader = easyocr.Reader(["de", "en"], gpu=False)
        results = reader.readtext(path, detail=1)
        # results: list of (bbox, text, confidence)
        lines = []
        for bbox, text, conf in results:
            lines.append(text)
        return "\n".join(lines)
    except Exception as e:
        raise RuntimeError(f"OCR mit easyocr fehlgeschlagen: {e}") from e


# ---------------------------------------------------------------------------
# 3. Textsuche im OCR-Ergebnis
# ---------------------------------------------------------------------------

def search_in_text(text: str, query: str) -> list:
    """
    Sucht nach `query` im OCR-Text (Case-insensitive).

    Returns:
        Liste von Treffern mit Zeilennummer und Kontext.
        Jeder Trefer ist ein dict::

            {
                "zeile": int,
                "text":  str,   # die gesamte Zeile
                "index": int,   # Position des Treffers in der Zeile
            }
    """
    if not text or not query:
        return []

    query_lower = query.lower()
    results = []
    lines = text.split("\n")

    for i, line in enumerate(lines, start=1):
        idx = line.lower().find(query_lower)
        if idx != -1:
            results.append({
                "zeile": i,
                "text": line.strip(),
                "index": idx,
            })

    return results


def format_search_results(results: list, query: str) -> str:
    """Formatiert Suchergebnisse als lesbaren String."""
    if not results:
        return f"Keine Treffer für '{query}' gefunden."

    lines = [f"--- {len(results)} Treffer für '{query}' ---"]
    for r in results:
        # Markiere die Fundstelle im Kontext
        line = r["text"]
        idx = r["index"]
        marked = line[:idx] + ">>" + line[idx:idx + len(query)] + "<<" + line[idx + len(query):]
        lines.append(f"  Zeile {r['zeile']}: {marked}")
    return "\n".join(lines)


# ---------------------------------------------------------------------------
# 4. Kombinierte Analyse: Screenshot + OCR + optionale Suche
# ---------------------------------------------------------------------------

def analyze_screenshot(path: str = None, search: str = None,
                       engine: str = "pytesseract") -> dict:
    """
    Vollständige Screenshot-Analyse:
      1. Nimmt Screenshot auf (wenn kein Pfad angegeben).
      2. Führt OCR durch.
      3. Führt optionale Textsuche durch.

    Args:
        path:   Pfad zu einem vorhandenen Screenshot.
                Wenn None, wird ein neuer Screenshot erstellt.
        search: Optionaler Suchbegriff (String).
        engine: OCR-Engine ("pytesseract" oder "easyocr").

    Returns:
        Dict mit Struktur::

            {
                "datei":      str,   # Pfad zur Bilddatei
                "ocr_text":   str,   # erkannter Text
                "suchbegriff": str | None,
                "treffer":    list,  # Suchergebnisse (siehe search_in_text)
                "fehler":     str | None,
            }
    """
    result = {
        "datei": None,
        "ocr_text": None,
        "suchbegriff": search,
        "treffer": [],
        "fehler": None,
    }

    try:
        # 1. Screenshot erstellen oder vorhandene Datei verwenden
        if path is None:
            result["datei"] = take_screenshot()
        else:
            abs_path = _resolve_path(path)
            if not os.path.isfile(abs_path):
                raise FileNotFoundError(f"Datei nicht gefunden: {abs_path}")
            result["datei"] = abs_path

        # 2. OCR
        ocr_text = ocr_image(result["datei"], engine=engine)
        result["ocr_text"] = ocr_text

        # 3. Suche (optional)
        if search:
            treffer = search_in_text(ocr_text, search)
            result["treffer"] = treffer

    except Exception as e:
        result["fehler"] = str(e)

    return result


def format_analysis(analysis: dict) -> str:
    """
    Formatiert das Ergebnis von analyze_screenshot() als lesbaren String
    für die Ausgabe im Terminal.
    """
    parts = []

    if analysis["fehler"]:
        parts.append(f"Fehler: {analysis['fehler']}")
        return "\n".join(parts)

    # Dateiinfo
    parts.append(f"  Screenshot: {analysis['datei']}")

    # OCR-Text
    ocr = analysis.get("ocr_text", "")
    if ocr:
        parts.append(f"  OCR-Text ({len(ocr)} Zeichen):")
        parts.append(ocr)
    else:
        parts.append("  OCR-Text: (leer)")

    # Suchergebnisse
    suchbegriff = analysis.get("suchbegriff")
    treffer = analysis.get("treffer", [])
    if suchbegriff:
        parts.append("")
        parts.append(format_search_results(treffer, suchbegriff))

    return "\n".join(parts)


# ---------------------------------------------------------------------------
# 5. CLI — Direktaufruf (für schnelle Tests)
# ---------------------------------------------------------------------------

def main():
    """CLI-Einstiegspunkt für direkte Nutzung."""
    import argparse

    parser = argparse.ArgumentParser(
        description="GoInterpreter Screenshot & OCR Tool"
    )
    parser.add_argument("action", nargs="?",
                        choices=["screenshot", "ocr", "analyze", "search"],
                        default="analyze",
                        help="Aktion (Default: analyze)")
    parser.add_argument("path", nargs="?", default=None,
                        help="Pfad zur Bilddatei")
    parser.add_argument("--search", "-s", default=None,
                        help="Suchbegriff")
    parser.add_argument("--engine", "-e", default="pytesseract",
                        choices=["pytesseract", "easyocr"],
                        help="OCR-Engine (Default: pytesseract)")

    args = parser.parse_args()

    try:
        if args.action == "screenshot":
            path = take_screenshot(args.path)
            print(f"Screenshot gespeichert: {path}")

        elif args.action == "ocr":
            if not args.path:
                print("Fehler: --path ist erforderlich für OCR", file=sys.stderr)
                sys.exit(1)
            text = ocr_image(args.path, engine=args.engine)
            print(text)

        elif args.action == "search":
            if not args.path:
                print("Fehler: --path und --search sind erforderlich", file=sys.stderr)
                sys.exit(1)
            if not args.search:
                print("Fehler: --search ist erforderlich für search", file=sys.stderr)
                sys.exit(1)
            text = ocr_image(args.path, engine=args.engine)
            results = search_in_text(text, args.search)
            print(format_search_results(results, args.search))

        else:  # analyze
            analysis = analyze_screenshot(
                path=args.path,
                search=args.search,
                engine=args.engine,
            )
            print(format_analysis(analysis))

    except Exception as e:
        print(f"Fehler: {e}", file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
