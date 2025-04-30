import pickle
import logging
import os
from flask import Flask, request, jsonify
import nltk
from nltk.tokenize import word_tokenize
from nltk.corpus import stopwords
from nltk.stem import PorterStemmer, WordNetLemmatizer

app = Flask(__name__)

log_level = logging.DEBUG if os.getenv('FLASK_ENV', 'development') == 'development' else logging.INFO
logging.basicConfig(
    level=log_level,
    format='%(asctime)s [%(levelname)s] %(message)s'
)
logger = logging.getLogger(__name__)

# Ensure NLTK data is available
def ensure_nltk_data():
    required_datasets = ['punkt', 'punkt_tab', 'stopwords', 'wordnet']
    data_path = os.getenv('NLTK_DATA', '/usr/share/nltk_data')
    nltk.data.path.append(data_path)
    for dataset in required_datasets:
        try:
            nltk.data.find(dataset)
            logger.info(f"NLTK dataset '{dataset}' found in {data_path}")
        except LookupError:
            logger.warning(f"NLTK dataset '{dataset}' not found, attempting to download...")
            try:
                nltk.download(dataset, download_dir=data_path, quiet=False)
                logger.info(f"Successfully downloaded '{dataset}' to {data_path}")
            except Exception as e:
                logger.critical(f"Failed to download NLTK dataset '{dataset}': {str(e)}")
                raise

try:
    ensure_nltk_data()
except Exception as e:
    logger.critical(f"Cannot start app: {str(e)}")
    exit(1)

stemmer = PorterStemmer()
wnl = WordNetLemmatizer()
eng_stopwords = stopwords.words('english')

def read_model():
    try:
        with open("model.pickle", "rb") as file:
            logger.info("Model is available! Loading the model...")
            classifier = pickle.load(file)
            logger.info("Model loaded successfully!")
            classifier.show_most_informative_features(5)
            return classifier
    except Exception as e:
        logger.error(f"Failed to load model: {str(e)}")
        raise FileNotFoundError("Model is not available! Ensure model.pickle exists.")

try:
    classifier = read_model()
except Exception as e:
    logger.critical(f"Cannot start app: {str(e)}")
    exit(1)

def preprocess(document):
    words = word_tokenize(document.lower())
    words = [wnl.lemmatize(word) for word in words]
    words = [stemmer.stem(word) for word in words]
    return {word: True for word in words if word not in eng_stopwords and word.isalpha()}

@app.route('/predict_spam', methods=['POST'])
def predict_spam():
    try:
        if not request.is_json:
            logger.warning("Invalid request: Content-Type must be application/json")
            return jsonify({'error': 'Invalid JSON: Content-Type must be application/json'}), 400
        
        data = request.json
        if not data or 'text' not in data:
            logger.warning("Invalid request: 'text' field missing")
            return jsonify({'error': 'Missing "text" field in request body'}), 400
        
        text = data['text']
        if not text or len(text.split()) < 2:
            logger.warning("Invalid input: Text too short or empty")
            return jsonify({'error': 'Text must contain at least 2 words'}), 400

        # Preprocess and classify
        features = preprocess(text)
        prediction = classifier.classify(features)
        logger.info(f"Processed text: '{text[:50]}...' -> Prediction: {prediction}")

        return jsonify({
            'text': text,
            'prediction': prediction
        }), 200

    except Exception as e:
        logger.error(f"Error processing request: {str(e)}")
        return jsonify({'error': 'Internal server error'}), 500

@app.route('/health', methods=['GET'])
def health():
    try:
        nltk.data.find('punkt')
        return jsonify({'status': 'healthy'}), 200
    except Exception as e:
        logger.error(f"Health check failed: {str(e)}")
        return jsonify({'status': 'unhealthy', 'error': str(e)}), 500

if __name__ == '__main__':
    logger.info("Starting SpAYm Detection")
    app.run(host='0.0.0.0', port=5000, debug=os.getenv('FLASK_ENV') == 'development')