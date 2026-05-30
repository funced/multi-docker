from fastapi import FastAPI

app = FastAPI()

@app.get("/")
def read_root():
    return {"message": "Hello! Your multi-stage Python container is running perfectly! 🐍🚀"}

