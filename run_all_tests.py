"""Runs every environment's tests: `python run_all_tests.py`, or open this file and press the editor's Run button."""

import os
import sys
from pathlib import Path

import pytest

if __name__ == "__main__":
    # pytest.ini's testpaths only applies when pytest starts in the repo root.
    os.chdir(Path(__file__).resolve().parent)
    sys.exit(pytest.main(["-v", *sys.argv[1:]]))
