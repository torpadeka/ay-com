export interface GetUserByTokenResponse {
    userId: number;
    name: String;
    username: String;
    email: String;
    profilePictureUrl: String;
    bannerUrl: String;
    bio: String;
    isBanned: Boolean;
    isPremium: Boolean;
    isPrivate: Boolean;
    isVerified: Boolean;
    registrationVerified: Boolean;
}
