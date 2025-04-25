import pytest
from flask import Flask
from unittest.mock import patch, Mock
from main import app, preprocess

@pytest.fixture
def client():
    app.config['TESTING'] = True
    with app.test_client() as client:
        yield client

@pytest.fixture
def mock_classifier():
    classifier = Mock()
    classifier.classify.return_value = 'spam'
    classifier.show_most_informative_features = Mock()
    return classifier

def test_preprocess():
    tests = [
        {
            "input": "Free money now!!!",
            "expected_contains": ["free", "money"],  # 'now' is a stopword
            "expected_excludes": ["!!!"],
        },
        {
            "input": "Hello world",
            "expected_contains": ["hello", "world"],
            "expected_excludes": [],
        },
        {
            "input": "",
            "expected_contains": [],
            "expected_excludes": [],
        },
    ]
    for test in tests:
        result = preprocess(test["input"])
        for word in test["expected_contains"]:
            assert word in result.keys(), f"Expected {word} in {result.keys()}"
        for word in test["expected_excludes"]:
            assert word not in result.keys(), f"Unexpected {word} in {result.keys()}"

def test_predict_spam_endpoint(client, mock_classifier):
    with patch('main.classifier', mock_classifier):
        response = client.post('/predict_spam', json={"text": "Free money now!"})
        assert response.status_code == 200, f"Expected status 200, got {response.status_code}"
        data = response.get_json()
        assert data['text'] == "Free money now!", f"Expected text 'Free money now!', got {data['text']}"
        assert data['prediction'] == "spam", f"Expected prediction 'spam', got {data['prediction']}"

def test_predict_spam_missing_text(client):
    response = client.post('/predict_spam', json={})
    assert response.status_code == 400, f"Expected status 400, got {response.status_code}"
    data = response.get_json()
    assert data['error'] == "Missing \"text\" field in request body", f"Expected error 'Missing \"text\" field in request body', got {data['error']}"

def test_predict_spam_text_too_short(client):
    response = client.post('/predict_spam', json={"text": "hi"})
    assert response.status_code == 400, f"Expected status 400, got {response.status_code}"
    data = response.get_json()
    assert data['error'] == "Text must contain at least 2 words", f"Expected error 'Text must contain at least 2 words', got {data['error']}"

def test_predict_spam_invalid_json(client):
    response = client.post('/predict_spam', content_type='text/plain', data="invalid")
    assert response.status_code == 400, f"Expected status 400, got {response.status_code}"
    data = response.get_json()
    assert data['error'] == "Invalid JSON: Content-Type must be application/json", f"Expected error 'Invalid JSON: Content-Type must be application/json', got {data['error']}"