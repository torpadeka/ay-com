import api, { makeAuthenticatedRequest } from "./api";

// Define interfaces for request and response data
export interface ThreadData {
    userId: string;
    content: string;
    media?: File[];
    communityId: string;
    replyPolicy: string;
    scheduledAt: string;
    categoryId: string;
    pollQuestion: string;
}
// Generic response interfaces (adjust based on your proto definitions)
export interface CreateThreadResponse {
    threadId: string;
    message: string;
}

export async function createThread(data: ThreadData): Promise<CreateThreadResponse> {
    const formData = new FormData();
    formData.append("user_id", data.userId);
    formData.append("content", data.content);
    if (data.media) {
        data.media.forEach((file) => formData.append("media", file));
    }

    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post("/threads/create", formData, {
                headers: {
                    "Content-Type": "multipart/form-data",
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to create thread");
            }

            const { threadId, message } = response.data;
            return { threadId, message };
        } catch (error: any) {
            throw new Error(error.response?.data?.error || "Failed to create thread");
        }
    });
}
