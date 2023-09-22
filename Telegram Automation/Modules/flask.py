from flask import Flask, request, abort, jsonify
from dataclasses import dataclass
from typing import List
import threading
import json
import os

app = Flask(__name__)
apiKey = "YTUyOWYxOGE0ZGQ3ZTc4MjVkN2U1YTU1ZjNjODNjMGU0M2JlYWQ4NmUxMjQ3OGY4MmE3MGUzNGJlNmM1NWFkNzg3ZmMyZDZlOGZjNThlNTYyY2FiNTQ3MTY1NWViMWIzMGViOTI4NDliODE3ZTUxMjNjZjU1NzEwOWU3MTJmZjI="


@dataclass
class Instance:
    app_id: str
    app_name: str
    account_path: str
    proxy: str


@app.route("/forward-message", methods=["POST"])
def main_handler():
    if request.form["ApiKey"] != apiKey:
        abort(401)

    PID = request.form["Slot"]["PID"]
    Path = request.form["Slot"]["PathToBatch"]

    slot_info = json.load(open(Path))
    slot_info = {key.lower(): value for key, value in dict(slot_info).items()}

    if PID != slot_info["pid"]:
        abort(400)

    # Get all paths
    Instances: List[Instance]

    base_path = Path.replace("slot.json", "")
    configs_path = base_path + "Configs"
    accounts_path = base_path + "Accounts"

    for file in os.listdir(configs_path):
        account_number = file.split(".json")[0]
        handler = child_handler(
            f"{configs_path}/{account_number}.json",
            f"{accounts_path}/{account_number}.session",
            slot_info["Proxies"][str(account_number).lower()],
        )

        Instances.append(handler)

    threads: List[threading.Thread]

    for instance in Instances:
        task = threading.Thread(target=forward_message, args=(instance,))
        task.daemon = True
        task.start()

        threads.append(task)

    for thread in threads:
        thread.join()

    resp = jsonify(success=True)

    return resp


def child_handler(config_path: str, account_path: str, proxy: str) -> Instance:
    app_id: str
    app_name: str

    with open(config_path) as f:
        encoded = json.load(f)
        app_id = encoded["app_id"]
        app_name = encoded["app_name"]

    new_instance = Instance()

    new_instance.account_path = account_path
    new_instance.app_id = app_id
    new_instance.app_name = app_name
    new_instance.proxy = proxy
    
    return new_instance


def forward_message(session: Instance) -> None:
    pass
    
if __name__ == '__main__':
    app.run(host="localhost", port=5920, debug=True)
