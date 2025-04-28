import axios from "axios";

// Check if the user is logged in by verifying the JWT token
export async function isLoggedIn(): Promise<boolean> {
    const token = localStorage.getItem("jwtToken");
    if (!token) {
        return false;
    }

    try {
        const response = await axios.post(
            "http://localhost:8080/api/verify-token",
            {
                token,
            }
        );
        return response.status === 200; // Token is valid
    } catch (error) {
        console.error("Token verification failed:", error);
        localStorage.removeItem("jwtToken"); // Remove invalid token
        return false;
    }
}

// Get the JWT token
export function getToken(): string | null {
    return localStorage.getItem("jwtToken");
}

// Set the JWT token
export function setToken(token: string): void {
    localStorage.setItem("jwtToken", token);
}

// Clear the JWT token (logout)
export function clearToken(): void {
    localStorage.removeItem("jwtToken");
}
