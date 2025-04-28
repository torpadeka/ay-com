import axios from "axios";

export function setUserId(userId: string): void {
  localStorage.setItem("userId", userId);
}

export function getUserId(): string | null {
  return localStorage.getItem("userId");
}

export function clearUserId(): void {
  localStorage.removeItem("userId");
}

export function getToken(): string | null {
  return localStorage.getItem("jwtToken");
}

export function setToken(token: string): void {
  localStorage.setItem("jwtToken", token);
}

export function clearToken(): void {
  localStorage.removeItem("jwtToken");
  localStorage.removeItem("userId");
}

export async function isLoggedIn(): Promise<boolean> {
  const token = getToken();
  if (!token) {
    return false;
  }

  try {
    const response = await axios.post(
      "http://localhost:8080/api/verify-token",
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

export async function isEmailVerified(): Promise<boolean> {
  const userId = getUserId();
  const token = getToken();
  if (!userId || !token) {
    return false;
  }

  try {
    const response = await axios.post(
      "http://localhost:8080/api/check-verification",
      { userId },
      { headers: { Authorization: `Bearer ${token}` } }
    );
    return response.data.isVerified;
  } catch (error) {
    console.error("Verification check failed:", error);
    return false;
  }
}

export async function registerUser(formData: FormData): Promise<{ userId: string; token: string }> {
  try {
    const response = await axios.post(
      "http://localhost:8080/api/register",
      formData,
      {
        headers: {
          "Content-Type": "multipart/form-data",
        },
      }
    );
    const { userId, token } = response.data;
    if (!token) {
      throw new Error("No token returned from server");
    }
    return { userId, token };
  } catch (error: any) {
    throw new Error(error.response?.data?.error || "Registration failed");
  }
}