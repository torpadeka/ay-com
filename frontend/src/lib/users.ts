import { AxiosError, type AxiosResponse } from "axios";
import api, { makeAuthenticatedRequest } from "./api";
import { session } from "./stores";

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

export interface GetUserByTokenResponse {
    userId: number;
    name: string;
    username: string;
    email: string;
    profilePictureUrl: string;
    bannerUrl: string;
    bio: string;
    isBanned: boolean;
    isPremium: boolean;
    isPrivate: boolean;
    isVerified: boolean;
    isAdmin: boolean;
    registrationVerified: boolean;
}

export interface GetUserByIdResponse {
    userId: number;
    name: string;
    username: string;
    email: string;
    profilePictureUrl: string;
    bannerUrl: string;
    bio: string;
    isBanned: boolean;
    isPremium: boolean;
    isPrivate: boolean;
    isVerified: boolean;
    isAdmin: boolean;
    registrationVerified: boolean;
    createdAt: string;
    date_of_birth: string;
    gender: string;
}

export interface UserInfo {
    user_id: string;
    name: string;
    username: string;
    profile_picture_url: string;
}

export interface UserDetails {
    userId: string;
    name: string;
    username: string;
    email: string;
    profilePictureUrl: string;
    bannerUrl: string;
    bio: string;
    isBanned: boolean;
    isPremium: boolean;
    isPrivate: boolean;
    isVerified: boolean;
    registrationVerified: boolean;
    deactivated: boolean;
    createdAt: string;
}

export interface SearchUsersResponse {
    users: UserInfo[];
}

export interface FollowResponse {
    success: boolean;
    message: string;
}

export interface CheckFollowStatusResponse {
    is_following: boolean;
    message: string;
}

// Existing functions remain unchanged...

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
    } catch (error: unknown) {
        if (error instanceof AxiosError) return null;
        else return null;
    }
}

export async function startSessionRefresh() {
    const refreshInterval = 30 * 60 * 1000; // 30 minutes in milliseconds
    let intervalId: NodeJS.Timeout | null = null;

    const refreshToken = async () => {
        const currentSession = await getSessionData();
        if (!currentSession || !currentSession.refreshToken) {
            return;
        }

        try {
            const response = await api.post(
                "/refresh-token",
                {},
                { withCredentials: true }
            );
            if (response.status === 200) {
                const sessionData = await getSessionData();
                session.set(sessionData);
            } else {
                throw new Error(
                    `Refresh failed with status ${response.status}`
                );
            }
        } catch (error: unknown) {
            if (error instanceof AxiosError && error.response?.status === 401) {
                if (intervalId) {
                    clearInterval(intervalId);
                }
                session.set(null);
            }
        }
    };

    intervalId = setInterval(refreshToken, refreshInterval);
    return intervalId;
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
    } catch (error: unknown) {
        if (error instanceof AxiosError)
            throw new Error(
                `Error checking credentials availability: ${error.response?.data.error}`
            );
        return null;
    }
}

export async function refreshSession(): Promise<SessionData | null> {
    const currentSession = await getSessionData();
    if (!currentSession || !currentSession.refreshToken) {
        return null;
    }

    try {
        const response = await api.post(
            "/refresh-token",
            {},
            { withCredentials: true }
        );
        if (response.status === 200) {
            const session = await getSessionData();
            if (!session) {
                throw new Error("Failed to fetch session data after refresh");
            }
            return session;
        }
        return null;
    } catch (error: unknown) {
        if (error instanceof AxiosError)
            throw new Error(
                `Failed to fetch session data: ${error.response?.data.error}`
            );
        return null;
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
    } catch (error: unknown) {
        if (error instanceof AxiosError)
            throw new Error(
                error.response?.data?.error || "Registration failed"
            );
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
    } catch (error: unknown) {
        if (error instanceof AxiosError)
            throw new Error(error.response?.data?.error || "Login failed");
    }
}

export async function logout(): Promise<void> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response: AxiosResponse = await api.post(
                "/logout",
                {},
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                    withCredentials: true,
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to logout");
            }

            session.set(null);
            await new Promise((resolve) => setTimeout(resolve, 100));
            window.location.href = "/login";
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to logout"
                );
            }
            throw new Error("Failed to logout");
        }
    });

    return result;
}

export async function verifyUser(
    userId: string,
    verificationCode: string
): Promise<{ success: boolean; message?: string } | null> {
    try {
        const response = await api.post(
            "/verify",
            {
                user_id: userId,
                verification_code: verificationCode,
            },
            { withCredentials: true }
        );

        if (response.status === 200) {
            const data = response.data;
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
    } catch (error: unknown) {
        if (error instanceof AxiosError)
            throw new Error(
                error.response?.data?.error ||
                    "An error occurred during verification"
            );
        return null;
    }
}

export async function resendVerificationCode(
    userId: string
): Promise<{ success: boolean; message?: string } | null> {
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
    } catch (error: unknown) {
        if (error instanceof AxiosError)
            throw new Error(
                error.response?.data?.error ||
                    "An error occurred while resending the code"
            );
        return null;
    }
}

export async function getUserByToken(): Promise<GetUserByTokenResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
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
            isAdmin,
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
            isAdmin: isAdmin,
            registrationVerified,
        };
    });

    return result;
}

export async function completeGoogleUserData(
    formData: FormData
): Promise<void> {
    try {
        await makeAuthenticatedRequest(async (accessToken) => {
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
    } catch (error: unknown) {
        if (error instanceof AxiosError)
            throw new Error(
                error.response?.data?.error || "Data completion failed"
            );
    }
}

export async function getUserById(
    userId: string
): Promise<GetUserByIdResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response: AxiosResponse<GetUserByIdResponse> = await api.get(
                `/user/${userId}`,
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to fetch user data");
            }

            const {
                userId: userIdFromResponse,
                name,
                username,
                email,
                profilePictureUrl,
                bannerUrl,
                bio,
                isBanned,
                isPremium,
                isPrivate,
                isVerified,
                isAdmin,
                registrationVerified,
                createdAt,
                date_of_birth, // New field
                gender, // New field
            } = response.data;

            return {
                userId: userIdFromResponse,
                name,
                username,
                email,
                profilePictureUrl,
                bannerUrl,
                bio: bio || "",
                isBanned,
                isPremium,
                isPrivate,
                isVerified,
                isAdmin,
                registrationVerified,
                createdAt,
                date_of_birth, // Include new field
                gender, // Include new field
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to fetch user data"
                );
            }
            throw new Error("Failed to fetch user data");
        }
    });

    return result;
}

export async function getFollowers(userId: string): Promise<UserInfo[] | null> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response: AxiosResponse<{ followers: UserInfo[] }> =
                await api.get(`/user/${userId}/followers`, {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                });

            if (response.status !== 200) {
                throw new Error("Failed to fetch followers");
            }

            return response.data.followers;
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to fetch followers"
                );
            }
            throw new Error("Failed to fetch followers");
        }
    });

    return result;
}

export async function getFollowing(userId: string): Promise<UserInfo[] | null> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response: AxiosResponse<{ following: UserInfo[] }> =
                await api.get(`/user/${userId}/following`, {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                });

            if (response.status !== 200) {
                throw new Error("Failed to fetch following");
            }

            return response.data.following;
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to fetch following"
                );
            }
            throw new Error("Failed to fetch following");
        }
    });

    return result;
}

export async function followUser(
    followingId: string
): Promise<FollowResponse | null> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const sessionData = await getSessionData();
            if (!sessionData) throw new Error("No active session");

            const response: AxiosResponse<FollowResponse> = await api.post(
                "/follow",
                { follower_id: sessionData.userId, following_id: followingId },
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to follow user");
            }

            return response.data;
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to follow user"
                );
            }
            throw new Error("Failed to follow user");
        }
    });

    return result;
}

export async function unfollowUser(
    followingId: string
): Promise<FollowResponse | null> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const sessionData = await getSessionData();
            if (!sessionData) throw new Error("No active session");

            const response: AxiosResponse<FollowResponse> = await api.post(
                "/unfollow",
                { follower_id: sessionData.userId, following_id: followingId },
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to unfollow user");
            }

            return response.data;
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to unfollow user"
                );
            }
            throw new Error("Failed to unfollow user");
        }
    });

    return result;
}

export async function checkFollowStatus(
    followingId: string
): Promise<CheckFollowStatusResponse | null> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const sessionData = await getSessionData();
            if (!sessionData) throw new Error("No active session");

            const response: AxiosResponse<CheckFollowStatusResponse> =
                await api.post(
                    "/check-follow",
                    {
                        follower_id: sessionData.userId.toString(),
                        following_id: followingId,
                    },
                    {
                        headers: {
                            Authorization: `Bearer ${accessToken}`,
                        },
                    }
                );

            if (response.status !== 200) {
                throw new Error("Failed to check follow status");
            }

            return response.data;
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to check follow status"
                );
            }
            throw new Error("Failed to check follow status");
        }
    });

    return result;
}

export async function getUserByUsername(
    username: string
): Promise<UserDetails> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get(`/user/username/${username}`, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to fetch user by username");
            }

            const {
                userId,
                name,
                username: userUsername,
                email,
                profilePictureUrl,
                bannerUrl,
                bio,
                isBanned,
                isPremium,
                isPrivate,
                isVerified,
                registrationVerified,
                deactivated,
                createdAt,
            } = response.data;

            return {
                userId,
                name,
                username: userUsername,
                email,
                profilePictureUrl,
                bannerUrl,
                bio: bio || "",
                isBanned,
                isPremium,
                isPrivate,
                isVerified,
                registrationVerified,
                deactivated,
                createdAt,
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to fetch user by username"
                );
            }
            throw new Error("Failed to fetch user by username");
        }
    });

    return result;
}

export async function searchUsers(query: string): Promise<SearchUsersResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get("/user/search", {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                params: { query },
            });

            if (response.status !== 200) {
                throw new Error("Failed to search users");
            }

            return { users: response.data.users as UserInfo[] };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to search users"
                );
            }
            throw new Error("Failed to search users");
        }
    });

    return result;
}

export async function getTopUsersByFollowers(
    limit: number = 10
): Promise<UserInfo[] | null> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get("/user/top", {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                params: { limit },
            });

            if (response.status !== 200) {
                throw new Error("Failed to fetch top users by followers");
            }

            return response.data.users as UserInfo[];
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to fetch top users by followers"
                );
            }
            throw new Error("Failed to fetch top users by followers");
        }
    });

    return result;
}

export interface UpdateUserProfileResponse {
    success: boolean;
    message: string;
}

export async function updateUserProfile(
    formData: FormData
): Promise<UpdateUserProfileResponse | null> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post("/user/update", formData, {
                headers: {
                    "Content-Type": "multipart/form-data",
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to update user profile");
            }

            const { success, message } = response.data;
            return { success, message };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to update user profile"
                );
            }
            throw new Error("Failed to update user profile");
        }
    });

    return result;
}

export interface PaginationResponse {
    page: number;
    page_size: number;
    total_pages: number;
    total_items: number;
}

export interface ExploreUsersResponse {
    users: UserInfo[];
    pagination: PaginationResponse;
}

export async function exploreUsers(
    query: string,
    limit: number,
    page?: number,
    pageSize?: number
): Promise<ExploreUsersResponse | null> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get("/users/explore", {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                params: {
                    query,
                    limit,
                    page: page ? page.toString() : "",
                    page_size: pageSize ? pageSize.toString() : "",
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to explore users");
            }

            const { users, pagination } = response.data;
            return {
                users: users as UserInfo[],
                pagination: pagination,
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to explore users"
                );
            }
            throw new Error("Failed to explore users");
        }
    });

    return result;
}
