"""Keep socket evidence separate from asynchronous kernel console writes."""
from pathlib import Path


def probe_log(root: Path, role: str) -> Path:
    # Archived labs predating the virtio port have a combined console log.
    path = root / f"{role}.probe"
    return path if path.exists() else root / f"{role}.log"
