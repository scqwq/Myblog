"""Apply the most recent successful main-branch publications. Run via blogctl."""

import json
import os
import re
import subprocess
import tempfile
from pathlib import Path
from urllib.request import Request, urlopen


ENV_FILE = Path(".env.production")
STATE = Path(".myblog-auto-update.json")
GROUPS = {
    "WEB_IMAGE_TAG": ("publish-web.yml", ["web"]),
    "BACKEND_IMAGE_TAG": ("publish-backend.yml", ["interaction-rpc", "blog-api"]),
}


def latest(workflow):
    url = f"https://api.github.com/repos/scqwq/Myblog/actions/workflows/{workflow}/runs"
    headers = {"Accept": "application/vnd.github+json", "User-Agent": "myblog-updater"}
    if token := os.environ.get("MYBLOG_ACTIONS_READ_TOKEN"):
        headers["Authorization"] = f"Bearer {token}"
    request = Request(url + "?branch=main&status=success&per_page=1", headers=headers)
    with urlopen(request, timeout=25) as response:
        runs = json.load(response)["workflow_runs"]
    if not runs:
        return None
    run = runs[0]
    if not re.fullmatch(r"[0-9a-f]{40}", run["head_sha"]):
        raise ValueError(f"Invalid image tag from {workflow}")
    return [run["head_sha"], run["id"], run["run_attempt"]]


def write_atomic(path, content):
    with tempfile.NamedTemporaryFile(dir=path.parent, delete=False, mode="w",
                                     encoding="utf-8", newline="") as tmp:
        name = tmp.name
        try:
            tmp.write(content)
            tmp.flush()
            os.fsync(tmp.fileno())
        except BaseException:
            os.unlink(name)
            raise
    try:
        os.replace(name, path)
    finally:
        Path(name).unlink(missing_ok=True)


def compose(*args, tags=None, capture=False):
    result = subprocess.run(
        ["docker", "compose", "--env-file", str(ENV_FILE), "-f",
         "compose.production.yaml", *args],
        env={**os.environ, **(tags or {})}, check=True, text=True,
        stdout=subprocess.PIPE if capture else None,
    )
    return result.stdout


def main():
    state = json.loads(STATE.read_text()) if STATE.exists() else {}
    content = ENV_FILE.read_bytes().decode("utf-8")
    tags = {}
    services = []
    for key, (workflow, group) in GROUPS.items():
        release = latest(workflow)
        if release is None:
            continue
        pattern = re.compile(rf"^{key}=([^\r\n]*)", re.MULTILINE)
        values = pattern.findall(content)
        if len(values) != 1:
            raise ValueError(f"Expected one {key}= line in {ENV_FILE}")
        if state.get(key) == release and values[0] == release[0]:
            continue
        tags[key] = release[0]
        services.extend(group)
        content = pattern.sub(f"{key}={release[0]}", content)
        state[key] = release

    if not services:
        print("No new publication.")
        return
    # Finish all downloads before making any changes to the running site.
    compose("pull", *services, tags=tags)
    if compose("ps", "--status", "running", "-q", capture=True).strip():
        compose("up", "-d", "--no-deps", "--wait", "--wait-timeout", "180",
                *services, tags=tags)
        compose("exec", "-T", "web", "sh", "-ec",
                "for i in $(seq 1 15); do "
                "wget -qO /dev/null http://127.0.0.1/api/posts/start-here/comments "
                "&& exit 0; sleep 2; done; exit 1", tags=tags)
    else:
        print("Blog is stopped. New images will be used on the next start.")
    write_atomic(ENV_FILE, content)
    write_atomic(STATE, json.dumps(state) + "\n")
    print("Updated", ", ".join(f"{key}={tag}" for key, tag in tags.items()))


if __name__ == "__main__":
    main()
