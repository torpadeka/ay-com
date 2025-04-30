import axios from "axios";

// Read the API base URL from environment variables
const API_BASE_URL = import.meta.env.VITE_API_BASE_URL;

// Validate the environment variable
if (!API_BASE_URL) {
    throw new Error(
        "VITE_API_BASE_URL is not defined in the environment variables."
    );
}

// Create an Axios instance with the base URL
const api = axios.create({
    baseURL: API_BASE_URL as string,
    headers: {
        "Content-Type": "application/json",
    },
});

export default api;
