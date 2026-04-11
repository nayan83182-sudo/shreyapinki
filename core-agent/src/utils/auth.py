import jwt
import os

SECRET_KEY = os.getenv("JWT_SECRET_KEY", "devsphere-secret-key")

def create_jwt(data: dict) -> str:
    return jwt.encode(data, SECRET_KEY, algorithm="HS256")

def verify_jwt(token: str) -> dict:
    return jwt.decode(token, SECRET_KEY, algorithms=["HS256"])
