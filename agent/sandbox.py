import pandas as pd
import json

def run():
    # Simulated insight for demo
    result = {
        "status": "success",
        "agent_insight": "Found variance in Q2 Volume for Client Globex",
        "discrepancies": [{"Client": "Globex", "Source_Bal": 5000, "Bank_Bal": 4950}]
    }
    print(json.dumps(result))

if __name__ == "__main__":
    run()
