import api from "./api"; // Import the centralized Axios instance
import type { GetUserByTokenResponse } from "src/models/models";

// Set user ID in localStorage
export function setUserId(userId: string): void {
    localStorage.setItem("userId", userId);
}

// Get user ID from localStorage
export function getUserId(): string | null {
    return localStorage.getItem("userId");
}

// Clear user ID from localStorage
export function clearUserId(): void {
    localStorage.removeItem("userId");
}

// Get JWT token from localStorage
export function getToken(): string | null {
    return localStorage.getItem("jwtToken");
}

// Set JWT token in localStorage
export function setToken(token: string): void {
    localStorage.setItem("jwtToken", token);
}

// Clear JWT token and user ID from localStorage
export function clearToken(): void {
    localStorage.removeItem("jwtToken");
    localStorage.removeItem("userId");
}

// Check if user is logged in by verifying the token
export async function isLoggedIn(): Promise<boolean> {
    const token = getToken();
    if (!token) {
        return false;
    }

    try {
        const response = await api.post(
            "/verify-token",
            { token },
            { headers: { Authorization: `Bearer ${token}` } }
        );
        return response.status === 200;
    } catch (error) {
        console.error("Token verification failed:", error);
        clearToken();
        return false;
    }
}

// Check if user's email is verified
export async function isEmailVerified(): Promise<boolean> {
    const userId = getUserId();
    const token = getToken();
    if (!userId || !token) {
        return false;
    }

    try {
        const response = await api.post(
            "/check-verification",
            { userId },
            { headers: { Authorization: `Bearer ${token}` } }
        );
        return response.data.isVerified;
    } catch (error) {
        console.error("Verification check failed:", error);
        return false;
    }
}

// Register a new user
export async function registerUser(
    formData: FormData
): Promise<{ userId: string; accessToken: string }> {
    try {
        const response = await api.post("/register", formData, {
            headers: {
                "Content-Type": "multipart/form-data",
            },
        });
        
        const { userId, accessToken } = response.data;
        if (!accessToken) {
            throw new Error("No token returned from server");
        }
        return { userId, accessToken };
    } catch (error: any) {
        throw new Error(error.response?.data?.error || "Registration failed");
    }
}

// Login a user
export async function loginUser(
    email: string,
    password: string
): Promise<{ userId: string; token: string }> {
    try {
        const response = await api.post("/login", { email, password });

        const { userId, accessToken } = response.data;
        if (!accessToken) {
            throw new Error("No token returned from server");
        }
        return { userId, token: accessToken };
    } catch (error: any) {
        throw new Error(error.response?.data?.error || "Login failed");
    }
}

// Fetch user data by token
export async function getUserByToken(): Promise<GetUserByTokenResponse> {
    const token = getToken();
    if (!token) {
        throw new Error("No token found. Please log in.");
    }

    try {
        const response = await api.get("/user/token", {
            headers: {
                Authorization: `Bearer ${token}`,
            },
        });

        if (response.status !== 200) {
            throw new Error("Failed to fetch user data");
        }

        // Deconstruct the response data to match GetUserByTokenResponse
        const {
            userId,
            name,
            username,
            email,
            profilePictureUrl,
            bannerUrl,
            bio,
            registrationVerified,
        } = response.data;

        // Construct the response object with default values for fields not in the API response
        const userData: GetUserByTokenResponse = {
            userId: parseInt(userId, 10), // Convert userId to number
            name,
            username,
            email,
            profilePictureUrl,
            bannerUrl,
            bio: bio || "", // Ensure bio is a string, default to empty if undefined
            isBanned: false, // Not provided by API, default to false
            isPremium: false, // Not provided by API, default to false
            isPrivate: false, // Not provided by API, default to false
            isVerified: registrationVerified, // Map registrationVerified to isVerified
            registrationVerified, // Keep as is
        };

        return userData;
    } catch (error: any) {
        // Handle specific error cases
        if (error.response?.status === 401) {
            clearToken();
            throw new Error("Unauthorized: Invalid or expired token. Please log in again.");
        }
        throw new Error(error.response?.data?.error || "Failed to fetch user data");
    }
}