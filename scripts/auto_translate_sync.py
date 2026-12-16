import json
import os
import re
import subprocess
import sys
import urllib.request
import urllib.error

REPO_DIR = os.path.expanduser("~/open-to-do-custom")
EN_PATH = os.path.join(REPO_DIR, "web/src/locales/messages.json")
KO_PATH = os.path.join(REPO_DIR, "web/src/locales/ko.json")
LM_URL = "http://localhost:1234/v1/chat/completions"
MODEL_NAME = "google/gemma-4-e4b"
BATCH_SIZE = 20

SYSTEM_PROMPT = (
    "You are a Korean UI translator for the OpenTodo task management app.\n"
    "Translate ONLY the English values in the given JSON into natural, concise Korean UI text.\n"
    "Rules:\n"
    "1. Return valid JSON with the exact same keys. Do not add, remove, or translate keys.\n"
    "2. Preserve all placeholders and formatting tags verbatim (e.g., {{count}}, {name}, %s, \\n, HTML tags).\n"
    "3. Use natural Korean UI phrasing.\n"
    "4. Output ONLY the raw JSON object. No markdown code fences, no explanations."
)

def run(cmd, check=True):
    return subprocess.run(cmd, cwd=REPO_DIR, text=True, capture_output=True, check=check)

def find_missing(en_node, ko_node, path=(), out=None):
    if out is None:
        out = []
    if isinstance(en_node, dict):
        ko_sub = ko_node if isinstance(ko_node, dict) else {}
        for k, v in en_node.items():
            find_missing(v, ko_sub.get(k), path + (k,), out)
    elif isinstance(en_node, str):
        if not isinstance(ko_node, str) or ko_node.strip() == "":
            out.append((path, en_node))
    return out

def set_nested(root, path, value):
    cur = root
    for k in path[:-1]:
        if k not in cur or not isinstance(cur[k], dict):
            cur[k] = {}
        cur = cur[k]
    cur[path[-1]] = value

def translate_batch(batch_dict):
    payload = {
        "model": MODEL_NAME,
        "temperature": 0.2,
        "messages": [
            {"role": "system", "content": SYSTEM_PROMPT},
            {"role": "user", "content": json.dumps(batch_dict, ensure_ascii=False)}
        ]
    }
    req = urllib.request.Request(
        LM_URL,
        data=json.dumps(payload).encode("utf-8"),
        headers={"Content-Type": "application/json"}
    )
    with urllib.request.urlopen(req, timeout=180) as resp:
        res = json.loads(resp.read().decode("utf-8"))
    content = res["choices"][0]["message"]["content"].strip()
    content = re.sub(r"^```(?:json)?\s*|\s*```$", "", content, flags=re.MULTILINE).strip()
    return json.loads(content)

def main():
    if run(["git", "remote", "get-url", "upstream"], check=False).returncode != 0:
        run(["git", "remote", "add", "upstream", "https://github.com/OpenTodoApp/OpenTodo.git"])

    print("1. 원본 저장소(upstream) 확인 중...")
    run(["git", "fetch", "upstream"])
    merge = run(["git", "merge", "upstream/main", "--no-edit"], check=False)
    if merge.returncode != 0:
        print("병합 충돌이 발생했습니다. 터미널에서 git status를 확인해 주세요.")
        sys.exit(1)

    with open(EN_PATH, "r", encoding="utf-8") as f:
        en_data = json.load(f)
    with open(KO_PATH, "r", encoding="utf-8") as f:
        ko_data = json.load(f)

    missing = find_missing(en_data, ko_data)
    if not missing:
        print("2. 새로 번역할 문구가 없습니다. 번역을 건너뜁니다.")
    else:
        print(f"2. 새 문구 {len(missing)}개 발견! gemma-4-e4b로 번역 시작...")
        for i in range(0, len(missing), BATCH_SIZE):
            chunk = missing[i:i + BATCH_SIZE]
            batch_input = {str(idx): item[1] for idx, item in enumerate(chunk)}
            try:
                translated = translate_batch(batch_input)
                for idx, (path, _) in enumerate(chunk):
                    if str(idx) in translated and isinstance(translated[str(idx)], str):
                        set_nested(ko_data, path, translated[str(idx)])
                print(f"   진행률: {min(i + BATCH_SIZE, len(missing))}/{len(missing)}")
            except Exception as e:
                print(f"번역 중 오류 발생 (LM Studio 서버가 켜져 있는지 확인하세요): {e}")
                sys.exit(1)

        with open(KO_PATH, "w", encoding="utf-8") as f:
            json.dump(ko_data, f, ensure_ascii=False, indent=2)
            f.write("\n")

    if run(["git", "status", "--porcelain"]).stdout.strip():
        run(["git", "add", "-A"])
        run(["git", "commit", "-m", "chore: sync upstream and update Korean translations"])

    ahead = run(["git", "rev-list", "--count", "origin/main..HEAD"]).stdout.strip()
    if ahead != "0":
        print("3. GitHub에 푸시 중...")
        run(["git", "push", "origin", "main"])
        print("완료! GitHub Actions에서 도커 이미지 빌드가 시작됩니다.")
    else:
        print("3. 변경 사항이 없어 최신 상태입니다.")

if __name__ == "__main__":
    main()
