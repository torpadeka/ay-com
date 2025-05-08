import axios from "axios";
import { getSessionData, refreshSession } from "./users";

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

export async function makeAuthenticatedRequest<T>(
    request: (accessToken: string) => Promise<T>
): Promise<T> {
    let session = await getSessionData();
    if (!session) {
        throw new Error("No session found when making authenticated request!");
    }

    let { accessToken } = session;

    try {
        return await request(accessToken);
    } catch (error: any) {
        if (error.response?.status === 401) {
            console.log("Access token expired, attempting to refresh...");
            const newSession = await refreshSession();
            if (!newSession) {
                throw new Error(
                    "Failed to refresh token. Please log in again."
                );
            }
            return await request(newSession.accessToken);
        }
        throw new Error(error.response?.data?.error || "Request failed");
    }
}

export default api;
