import inspect
import sys
from pathlib import Path


def resolve_input_filename() -> Path:
    """Determines the input file based on command-line flags."""
    is_test = "-test" in sys.argv or "-t" in sys.argv

    filename = "test.txt" if is_test else "input.txt"

    # Identify the directory of the calling module
    caller_file = Path(inspect.stack()[2].filename)
    day_directory = caller_file.parent

    return day_directory / filename


def read_file(filename: Path) -> list[str]:
    """Reads all lines from a given file path."""
    if not filename.exists():
        raise FileNotFoundError(f"reading file {filename}: file not found")

    content = filename.read_text(encoding="utf-8").strip()

    if not content:
        return []

    return content.splitlines()


def read_input() -> list[str]:
    """Reads test.txt or input.txt based on command-line flags."""
    try:
        filename = resolve_input_filename()
        return read_file(filename)
    except Exception as e:
        raise RuntimeError("unable to read input") from e
