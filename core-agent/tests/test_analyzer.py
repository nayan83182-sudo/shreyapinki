from src.analyzer.analyzer import analyze_code
from src.utils.auth import create_jwt, verify_jwt

def test_analyze_code():
    result = analyze_code("def foo(): pass")
    assert "security_flaws" in result
    assert "performance_bottlenecks" in result

def test_jwt():
    data = {"user": "test"}
    token = create_jwt(data)
    decoded = verify_jwt(token)
    assert decoded["user"] == "test"
