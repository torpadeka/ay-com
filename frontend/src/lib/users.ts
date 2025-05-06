import { AxiosError } from "axios";
import api from "./api";
import type { GetUserByTokenResponse } from "src/models/models";

export interface SessionData {
    accessToken: string;
    refreshToken: string;
    userId: string;
    isVerified: boolean;
    dataComplete: boolean;
}

export interface RegistrationAvailability {
    emailAvailable: boolean;
    usernameAvailable: boolean;
}

export async function getSessionData(): Promise<SessionData | null> {
    try {
        const response = await api.get("/session", {
            withCredentials: true,
        });
        const { accessToken, refreshToken, userId, isVerified, dataComplete } =
            response.data;
        if (
            accessToken &&
            refreshToken &&
            userId &&
            typeof isVerified === "boolean" &&
            typeof dataComplete === "boolean"
        ) {
            return {
                accessToken,
                refreshToken,
                userId,
                isVerified,
                dataComplete,
            };
        }
        return null;
    } catch (error) {
        if (error instanceof AxiosError) {
            console.error(
                "Failed to fetch session - Error:",
                error.response?.data || error.message
            );
        }
        return null;
    }
}

export async function checkRegistrationAvailability(
    email: string,
    username: string
): Promise<RegistrationAvailability | null> {
    try {
        const response = await api.post("/check-availability", {
            email: email,
            username: username,
        });
        if (response.status === 200) {
            const { emailAvailable, usernameAvailable } = response.data;
            return { emailAvailable, usernameAvailable };
        } else {
            return null;
        }
    } catch (error) {
        console.error("Failed to check username/email availability:", error);
        return null;
    }
}

async function refreshSession(): Promise<SessionData | null> {
    try {
        const response = await api.post(
            "/refresh-token",
            {},
            { withCredentials: true }
        );
        if (response.status === 200) {
            // Fetch updated session data after refresh
            const session = await getSessionData();
            if (!session) {
                throw new Error("Failed to fetch session data after refresh");
            }
            return session;
        }
        return null;
    } catch (error) {
        console.error("Failed to refresh session:", error);
        return null;
    }
}

async function makeAuthenticatedRequest<T>(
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
            // Token might be expired; attempt to refresh
            const newSession = await refreshSession();
            if (!newSession) {
                throw new Error(
                    "Failed to refresh token. Please log in again."
                );
            }

            // Retry the request with the new token
            try {
                return await request(newSession.accessToken);
            } catch (retryError: any) {
                throw new Error(
                    retryError.response?.data?.error ||
                        "Request failed after token refresh"
                );
            }
        }
        throw new Error(error.response?.data?.error || "Request failed");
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
    password: string,
    recaptchaToken: string
): Promise<void> {
    try {
        const response = await api.post(
            "/login",
            { email, password, recaptcha_token: recaptchaToken },
            { withCredentials: true }
        );

        if (response.status !== 200) {
            throw new Error("Login failed");
        }
    } catch (error: any) {
        throw new Error(error.response?.data?.error || "Login failed");
    }
}

export async function verifyUser(
    userId: string,
    verificationCode: string
): Promise<{ success: boolean; message?: string }> {
    try {
        const response = await api.post(
            "/verify",
            {
                user_id: userId,
                verification_code: verificationCode,
            },
            { withCredentials: true }
        );
        console.log("Verification response:", response); // Debug log

        if (response.status === 200) {
            const data = response.data;
            // Handle different possible response structures
            const success =
                data.success !== undefined
                    ? data.success
                    : data.status === "success";
            const message =
                data.message || data.msg || "Verification processed";
            return { success, message };
        } else {
            throw new Error("Verification failed");
        }
    } catch (error: any) {
        console.error(
            "Verification error:",
            error.response?.data || error.message
        ); // Debug log
        throw new Error(
            error.response?.data?.error ||
                "An error occurred during verification"
        );
    }
}

export async function resendVerificationCode(
    userId: string
): Promise<{ success: boolean; message?: string }> {
    try {
        const response = await api.post("/resend", { user_id: userId });

        if (response.status === 200) {
            return {
                success: response.data.success,
                message: response.data.message,
            };
        } else {
            throw new Error("Failed to resend verification code");
        }
    } catch (error: any) {
        throw new Error(
            error.response?.data?.error ||
                "An error occurred while resending the code"
        );
    }
}

export async function getUserByToken(): Promise<GetUserByTokenResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        console.log("Getting user by token, access token:", accessToken);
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
    });

    return result;
}

export async function completeGoogleUserData(
    formData: FormData
): Promise<void> {
    try {
        const result = await makeAuthenticatedRequest(async (accessToken) => {
            const response = await api.post(
                "/complete-google-user-data",
                formData,
                {
                    headers: {
                        "Content-Type": "multipart/form-data",
                        Authorization: `Bearer ${accessToken}`,
                    },
                    withCredentials: true,
                }
            );

            if (response.status !== 200) {
                throw new Error("Data completion failed");
            }
        });
    } catch (error: any) {
        throw new Error(
            error.response?.data?.error || "Data completion failed"
        );
    }
}
