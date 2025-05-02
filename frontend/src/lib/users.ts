import { AxiosError } from "axios";
import api from "./api";
import type { GetUserByTokenResponse } from "src/models/models";

export interface SessionData {
    accessToken: string;
    refreshToken: string;
    userId: string;
    isVerified: boolean;
}

export async function getSessionData(): Promise<SessionData | null> {
    try {
        const response = await api.get("/session", {
            withCredentials: true,
        });
        console.log("Response data:", response.data); // Debug log
        const { accessToken, refreshToken, userId, isVerified } = response.data;
        if (
            accessToken &&
            refreshToken &&
            userId &&
            typeof isVerified === "boolean"
        ) {
            let sessionData: SessionData = {
                accessToken,
                refreshToken,
                userId,
                isVerified,
            };
            return sessionData;
        }
        return null;
    } catch (error) {
        if (error instanceof AxiosError) {
            console.error(
                "Failed to fetch session - Error:",
                error.response?.data || error.message
            );
            return null;
        }
    }
    return null;
}

// Refresh the session using the refresh token
async function refreshSession(): Promise<boolean> {
    try {
        const response = await api.post(
            "/refresh-token",
            {},
            { withCredentials: true }
        );
        if (response.status === 200) {
            return true; // Successfully refreshed
        }
        return false;
    } catch (error) {
        console.error("Failed to refresh session:", error);
        return false;
    }
}

// Check if user is logged in by verifying the token, with refresh logic
export async function isLoggedIn(): Promise<boolean> {
    let session = await getSessionData();
    if (!session) {
        return false;
    }
    let { accessToken } = session;

    try {
        const response = await api.post(
            "/verify-token",
            { token: accessToken },
            { headers: { Authorization: `Bearer ${accessToken}` } }
        );
        return response.status === 200;
    } catch (error: any) {
        if (error.response?.status === 401) {
            // Token might be expired; attempt to refresh
            const refreshed = await refreshSession();
            if (refreshed) {
                // Fetch updated session data after refresh
                session = await getSessionData();
                if (!session) {
                    return false;
                }
                accessToken = session.accessToken;
                // Retry the verification with the new token
                const retryResponse = await api.post(
                    "/verify-token",
                    { token: accessToken },
                    { headers: { Authorization: `Bearer ${accessToken}` } }
                );
                return retryResponse.status === 200;
            }
        }
        console.error("Token verification failed:", error);
        return false;
    }
}

export async function isEmailVerified(): Promise<boolean> {
    const session = await getSessionData();
    if (!session) {
        return false;
    }
    return session.isVerified;
}

export async function registerUser(formData: FormData): Promise<void> {
    try {
        const response = await api.post("/register", formData, {
            headers: {
                "Content-Type": "multipart/form-data",
            },
            withCredentials: true,
        });

        if (response.status !== 200) {
            throw new Error("Registration failed");
        }
    } catch (error: any) {
        throw new Error(error.response?.data?.error || "Registration failed");
    }
}

export async function loginUser(
    email: string,
    password: string
): Promise<void> {
    try {
        const response = await api.post(
            "/login",
            { email, password },
            { withCredentials: true }
        );

        if (response.status !== 200) {
            throw new Error("Login failed");
        }
    } catch (error: any) {
        throw new Error(error.response?.data?.error || "Login failed");
    }
}

export async function getUserByToken(): Promise<GetUserByTokenResponse> {
    let session = await getSessionData();
    if (!session) {
        throw new Error("No token found. Please log in.");
    }
    let { accessToken } = session;

    try {
        const response = await api.get("/user/token", {
            headers: {
                Authorization: `Bearer ${accessToken}`,
            },
        });

        if (response.status !== 200) {
            throw new Error("Failed to fetch user data");
        }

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

        return {
            userId: parseInt(userId, 10),
            name,
            username,
            email,
            profilePictureUrl,
            bannerUrl,
            bio: bio || "",
            isBanned: false,
            isPremium: false,
            isPrivate: false,
            isVerified: registrationVerified,
            registrationVerified,
        };
    } catch (error: any) {
        if (error.response?.status === 401) {
            // Token might be expired; attempt to refresh
            const refreshed = await refreshSession();
            if (refreshed) {
                session = await getSessionData();
                if (!session) {
                    throw new Error(
                        "No token found after refresh. Please log in."
                    );
                }
                accessToken = session.accessToken;
                // Retry the request with the new token
                const retryResponse = await api.get("/user/token", {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                });

                if (retryResponse.status !== 200) {
                    throw new Error("Failed to fetch user data after refresh");
                }

                const {
                    userId,
                    name,
                    username,
                    email,
                    profilePictureUrl,
                    bannerUrl,
                    bio,
                    registrationVerified,
                } = retryResponse.data;

                return {
                    userId: parseInt(userId, 10),
                    name,
                    username,
                    email,
                    profilePictureUrl,
                    bannerUrl,
                    bio: bio || "",
                    isBanned: false,
                    isPremium: false,
                    isPrivate: false,
                    isVerified: registrationVerified,
                    registrationVerified,
                };
            }
            throw new Error(
                "Unauthorized: Invalid or expired token. Please log in again."
            );
        }
        throw new Error(
            error.response?.data?.error || "Failed to fetch user data"
        );
    }
}
