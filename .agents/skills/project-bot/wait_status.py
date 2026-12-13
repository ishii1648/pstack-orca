"""Read the linked one-shot wait without changing the Item or the automation."""
import json
import subprocess
import sys


def inspect(result, number, registration):
    item = result["item"]
    if item["number"] != number:
        return "unknown"
    links = [link for link in item["links"] if link["kind"] == "automation"]
    matches = [link for link in links if link["ref"] == registration]
    if len(matches) != 1:
        return "unknown"
    if any(link.get("active") is True for link in links):
        return "active"
    if any(link.get("active") is not False for link in links):
        return "unknown"
    for row in result["events"]:
        if (row["kind"] == "wait_ended" and row["actor"]["kind"] == "orca"
                and row["data"]["id"] == registration and row["data"].get("runId")):
            return "ended"
    return "unknown"


if __name__ == "__main__":
    try:
        number = int(sys.argv[1])
        raw = subprocess.check_output(["orca", "bot", "item", "show", str(number), "--json"], timeout=15)
        status = inspect(json.loads(raw)["result"], number, sys.argv[2])
    except (ValueError, TypeError, IndexError, KeyError, AttributeError, OSError, subprocess.SubprocessError):
        status = "unknown"
    print(status)
    sys.exit({"ended": 0, "active": 1, "unknown": 2}[status])
