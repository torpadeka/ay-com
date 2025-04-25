import nltk
import pickle
import string
import pandas as pd

from nltk import FreqDist
from nltk.tokenize import word_tokenize
from nltk.corpus import stopwords, wordnet
from nltk.stem import PorterStemmer, WordNetLemmatizer
from nltk.tag import pos_tag
from random import shuffle

nltk.download("stopwords")
nltk.download("punkt")
nltk.download('punkt_tab')
nltk.download("averaged_perceptron_tagger")
nltk.download("wordnet")
nltk.download('averaged_perceptron_tagger_eng')


# Filter dataset to only take the first 2 columns
df = pd.read_csv('spam.csv', encoding='latin-1')

df_filtered = df[['v1', 'v2']]

df_filtered.to_csv('spam_filtered.csv', index=False)


stemmer = PorterStemmer()
wnl = WordNetLemmatizer()
eng_stopwords = stopwords.words("english")

def preprocessing(document):
	words = word_tokenize(document.lower())
	
	words = [wnl.lemmatize(word) for word in words]
	words = [stemmer.stem(word) for word in words]

	return {word: True for word in words if word not in eng_stopwords and word.isalpha()}

def train_model():
	dataset = pd.read_csv("spam_filtered.csv")

	features_sets = [(preprocessing(text), label) for text, label in zip(dataset["v2"], dataset["v1"])]

	shuffle(features_sets)

	split_index = int(len(features_sets) * .85)
	train_set, test_set = features_sets[:split_index], features_sets[split_index:]

	classifier = nltk.NaiveBayesClassifier.train(train_set)

	accuracy = nltk.classify.accuracy(classifier, test_set)
	print("Accuracy: ", accuracy)

	classifier.show_most_informative_features(5)

	file = open("model.pickle", "wb")
	pickle.dump(classifier, file)
	file.close()

	return classifier

def write_review():
    while True:
        review = input("Input your review [>= 2 words]: ")
        
        words = review.split()
        
        if len(words) > 1:
            print("Review added!")
            return review
        else:
            print("Your review must consisst of at least 2 words!")
     
def analyze_review(review, classifier):
    if len(review) == 0:
        print("Review is empty!")
        return
    
    words = word_tokenize(review.lower())
    
    words = FreqDist([word for word in words if word.isalpha() and word not in string.punctuation])
    
    tagged = pos_tag(words)
    
    print("Review Part of Speech Tag: ")
    
    for i, word in enumerate(tagged):
        print(f"{i+1}. {word[0]}, {word[1]}")
    
    for word in words:
        print("==============")
        print(f"Word: {word}")
        print("==============")
        
        synsets = wordnet.synsets(word)
        synonyms = []
        antonyms = []
        
        for synset in synsets:
            for lemma in synset.lemmas():
                 synonyms.append(lemma.name())
                 for antonym in lemma.antonyms():
                     antonyms.append(antonym.name())
        
        print("Synonyms: ")
        
        if len(synonyms) == 0:
            print("No synonym detected!")
        else:
            for syn in synonyms[:5]:
                print(f"(+){syn}")
                
        print("Antonyms: ")
        
        if len(antonyms) == 0:
            print("No antonym detected!")
        else:
            for antonym in antonyms[:5]:
                print(f"(-){antonym}")
                
        print("===========================")    
    
    clean_review = [word for word in word_tokenize(review) if word not in string.punctuation and word not in eng_stopwords]
    
    clean_review = [wnl.lemmatize(stemmer.stem(word)) for word in clean_review] 	
    
    result = classifier.classify(FreqDist(clean_review))
    
    print(f"Your Review: {review}")
    print(f"Review Category: {result}")

# Train the model and save model.pickle
train_model()

