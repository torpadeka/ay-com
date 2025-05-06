export interface GetUserByTokenResponse {
    userId: number;
    name: string;
    username: string;
    email: string;
    profilePictureUrl: string;
    bannerUrl: string;
    bio: string;
    isBanned: Boolean;
    isPremium: Boolean;
    isPrivate: Boolean;
    isVerified: Boolean;
    registrationVerified: Boolean;
}
