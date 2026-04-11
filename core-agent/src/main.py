from fastapi import FastAPI
from pydantic import BaseModel
import uvicorn

app = FastAPI(title="DevSphere Core Agent API")

class RepositoryData(BaseModel):
    repo_url: str

@app.post("/analyze")
def analyze_repo(data: RepositoryData):
    return {"status": "success", "repo_url": data.repo_url, "findings": [{"type": "security", "message": "Example flaw"}]}

if __name__ == "__main__":
    uvicorn.run(app, host="0.0.0.0", port=8000)
