<script lang="ts">
    import { 
        Bell, 
        Eye, 
        EyeOff, 
        Lock, 
        Monitor, 
        Palette, 
        Shield, 
        Trash2, 
        Type, 
        User, 
        UserMinus, 
        Users 
    } from "lucide-svelte";
    import { onMount } from "svelte";
    import { getUserByToken, type GetUserByTokenResponse } from "../lib/users";

    let userData = $state<GetUserByTokenResponse | null>(null);
    let selectedTab = $state("security");

    // Security settings
    let isPrivateAccount = $state(false);

    // Display settings
    let fontSize = $state("medium");
    let fontColor = $state("default");

    // Notification preferences
    let notificationSettings = $state({
        likes: true,
        reposts: true,
        follows: true,
        mentions: true,
        community: true
    });

    // Mock blocked accounts data
    let blockedAccounts = $state([
        { id: "1", username: "blockeduser1", name: "Blocked User 1", profilePicture: "/placeholder.svg?height=40&width=40" },
        { id: "2", username: "blockeduser2", name: "Blocked User 2", profilePicture: "/placeholder.svg?height=40&width=40" },
        { id: "3", username: "spammer123", name: "Spam Account", profilePicture: "/placeholder.svg?height=40&width=40" }
    ]);

    onMount(async () => {
        userData = await getUserByToken();
    });

    function selectTab(tab: string) {
        selectedTab = tab;
    }

    function togglePrivacy() {
        isPrivateAccount = !isPrivateAccount;
        // Here you would normally save to backend
        console.log("Account privacy changed to:", isPrivateAccount ? "Private" : "Public");
    }

    function changeFontSize(size: string) {
        fontSize = size;
        // Here you would normally save to backend and apply changes
        console.log("Font size changed to:", size);
    }

    function changeFontColor(color: string) {
        fontColor = color;
        // Here you would normally save to backend and apply changes
        console.log("Font color changed to:", color);
    }

    function toggleNotification(type: keyof typeof notificationSettings) {
        notificationSettings[type] = !notificationSettings[type];
        // Here you would normally save to backend
        console.log("Notification settings updated:", notificationSettings);
    }

    function unblockAccount(accountId: string) {
        blockedAccounts = blockedAccounts.filter(account => account.id !== accountId);
        // Here you would normally call unblock API
        console.log("Unblocked account:", accountId);
    }

    function deactivateAccount() {
        if (confirm("Are you sure you want to deactivate your account? This action cannot be undone.")) {
            // Here you would normally call deactivation API
            console.log("Account deactivation requested");
            alert("Account deactivation process would begin here");
        }
    }
</script>

<main>
    <div class="main-container hide-scrollbar">
        <div class="header">
            <h1 class="page-title themed-text">Settings</h1>
        </div>

        <div class="settings-layout">
            <!-- Settings Navigation -->
            <div class="settings-nav">
                <button 
                    class="nav-item {selectedTab === 'security' ? 'active' : ''}"
                    onclick={() => selectTab('security')}
                >
                    <Shield size={20} />
                    <span>Security</span>
                </button>
                
                <button 
                    class="nav-item {selectedTab === 'display' ? 'active' : ''}"
                    onclick={() => selectTab('display')}
                >
                    <Monitor size={20} />
                    <span>Display</span>
                </button>
                
                <button 
                    class="nav-item {selectedTab === 'account' ? 'active' : ''}"
                    onclick={() => selectTab('account')}
                >
                    <User size={20} />
                    <span>Your Account</span>
                </button>
                
                <button 
                    class="nav-item {selectedTab === 'blocked' ? 'active' : ''}"
                    onclick={() => selectTab('blocked')}
                >
                    <UserMinus size={20} />
                    <span>Blocked Accounts</span>
                </button>
                
                <button 
                    class="nav-item {selectedTab === 'notifications' ? 'active' : ''}"
                    onclick={() => selectTab('notifications')}
                >
                    <Bell size={20} />
                    <span>Notification Preferences</span>
                </button>
            </div>

            <!-- Settings Content -->
            <div class="settings-content">
                {#if selectedTab === 'security'}
                    <div class="content-section">
                        <div class="section-header">
                            <h2 class="themed-text">Security Settings</h2>
                            <p class="themed-text-invert">Manage your account privacy and security preferences</p>
                        </div>

                        <div class="setting-item">
                            <div class="setting-info">
                                <div class="setting-title themed-text">Account Privacy</div>
                                <div class="setting-description themed-text-invert">
                                    {#if isPrivateAccount}
                                        Your account is private. Only approved followers can see your posts.
                                    {:else}
                                        Your account is public. Anyone can see your posts.
                                    {/if}
                                </div>
                            </div>
                            <div class="setting-control">
                                <button 
                                    class="privacy-toggle {isPrivateAccount ? 'private' : 'public'}"
                                    onclick={togglePrivacy}
                                >
                                    {#if isPrivateAccount}
                                        <Lock size={16} />
                                        Private
                                    {:else}
                                        <Eye size={16} />
                                        Public
                                    {/if}
                                </button>
                            </div>
                        </div>

                        <div class="setting-item">
                            <div class="setting-info">
                                <div class="setting-title themed-text">Two-Factor Authentication</div>
                                <div class="setting-description themed-text-invert">
                                    Add an extra layer of security to your account
                                </div>
                            </div>
                            <div class="setting-control">
                                <button class="secondary-button">Set up</button>
                            </div>
                        </div>

                        <div class="setting-item">
                            <div class="setting-info">
                                <div class="setting-title themed-text">Login Activity</div>
                                <div class="setting-description themed-text-invert">
                                    See where you're logged in and manage your sessions
                                </div>
                            </div>
                            <div class="setting-control">
                                <button class="secondary-button">View activity</button>
                            </div>
                        </div>
                    </div>
                {/if}

                {#if selectedTab === 'display'}
                    <div class="content-section">
                        <div class="section-header">
                            <h2 class="themed-text">Display Settings</h2>
                            <p class="themed-text-invert">Customize your viewing experience</p>
                        </div>

                        <div class="setting-item">
                            <div class="setting-info">
                                <div class="setting-title themed-text">Font Size</div>
                                <div class="setting-description themed-text-invert">
                                    Choose your preferred text size for better readability
                                </div>
                            </div>
                            <div class="setting-control">
                                <div class="font-size-options">
                                    <button 
                                        class="font-option {fontSize === 'small' ? 'active' : ''}"
                                        onclick={() => changeFontSize('small')}
                                    >
                                        <Type size={14} />
                                        Small
                                    </button>
                                    <button 
                                        class="font-option {fontSize === 'medium' ? 'active' : ''}"
                                        onclick={() => changeFontSize('medium')}
                                    >
                                        <Type size={16} />
                                        Medium
                                    </button>
                                    <button 
                                        class="font-option {fontSize === 'large' ? 'active' : ''}"
                                        onclick={() => changeFontSize('large')}
                                    >
                                        <Type size={18} />
                                        Large
                                    </button>
                                </div>
                            </div>
                        </div>

                        <div class="setting-item">
                            <div class="setting-info">
                                <div class="setting-title themed-text">Font Color</div>
                                <div class="setting-description themed-text-invert">
                                    Adjust text color for better visibility
                                </div>
                            </div>
                            <div class="setting-control">
                                <div class="color-options">
                                    <button 
                                        class="color-option {fontColor === 'default' ? 'active' : ''}"
                                        onclick={() => changeFontColor('default')}
                                    >
                                        <div class="color-preview default"></div>
                                        Default
                                    </button>
                                    <button 
                                        class="color-option {fontColor === 'high-contrast' ? 'active' : ''}"
                                        onclick={() => changeFontColor('high-contrast')}
                                    >
                                        <div class="color-preview high-contrast"></div>
                                        High Contrast
                                    </button>
                                    <button 
                                        class="color-option {fontColor === 'blue' ? 'active' : ''}"
                                        onclick={() => changeFontColor('blue')}
                                    >
                                        <div class="color-preview blue"></div>
                                        Blue Tint
                                    </button>
                                </div>
                            </div>
                        </div>

                        <div class="preview-section">
                            <h3 class="themed-text">Preview</h3>
                            <div class="preview-text font-{fontSize} color-{fontColor}">
                                This is how your text will appear with the selected settings. 
                                You can adjust the font size and color to match your preferences.
                            </div>
                        </div>
                    </div>
                {/if}

                {#if selectedTab === 'account'}
                    <div class="content-section">
                        <div class="section-header">
                            <h2 class="themed-text">Your Account</h2>
                            <p class="themed-text-invert">Manage your account settings and data</p>
                        </div>

                        <div class="setting-item">
                            <div class="setting-info">
                                <div class="setting-title themed-text">Account Information</div>
                                <div class="setting-description themed-text-invert">
                                    Update your personal information and contact details
                                </div>
                            </div>
                            <div class="setting-control">
                                <button class="secondary-button">Edit profile</button>
                            </div>
                        </div>

                        <div class="setting-item">
                            <div class="setting-info">
                                <div class="setting-title themed-text">Change Password</div>
                                <div class="setting-description themed-text-invert">
                                    Update your password to keep your account secure
                                </div>
                            </div>
                            <div class="setting-control">
                                <button class="secondary-button">Change password</button>
                            </div>
                        </div>

                        <div class="setting-item">
                            <div class="setting-info">
                                <div class="setting-title themed-text">Download Your Data</div>
                                <div class="setting-description themed-text-invert">
                                    Get a copy of your AY.com data including posts, media, and account information
                                </div>
                            </div>
                            <div class="setting-control">
                                <button class="secondary-button">Request archive</button>
                            </div>
                        </div>

                        <div class="danger-zone">
                            <h3 class="danger-title">Danger Zone</h3>
                            <div class="setting-item danger">
                                <div class="setting-info">
                                    <div class="setting-title">Deactivate Account</div>
                                    <div class="setting-description">
                                        Permanently deactivate your account. This action cannot be undone.
                                    </div>
                                </div>
                                <div class="setting-control">
                                    <button class="danger-button" onclick={deactivateAccount}>
                                        <Trash2 size={16} />
                                        Deactivate
                                    </button>
                                </div>
                            </div>
                        </div>
                    </div>
                {/if}

                {#if selectedTab === 'blocked'}
                    <div class="content-section">
                        <div class="section-header">
                            <h2 class="themed-text">Blocked Accounts</h2>
                            <p class="themed-text-invert">Manage accounts you've blocked</p>
                        </div>

                        {#if blockedAccounts.length === 0}
                            <div class="empty-state">
                                <UserMinus size={48} class="empty-icon" />
                                <h3 class="themed-text">No blocked accounts</h3>
                                <p class="themed-text-invert">You haven't blocked any accounts yet.</p>
                            </div>
                        {:else}
                            <div class="blocked-list">
                                {#each blockedAccounts as account}
                                    <div class="blocked-item">
                                        <div class="blocked-user-info">
                                            <img 
                                                src={account.profilePicture || "/placeholder.svg"} 
                                                alt={account.name}
                                                class="blocked-avatar"
                                            />
                                            <div class="blocked-details">
                                                <div class="blocked-name themed-text">{account.name}</div>
                                                <div class="blocked-username themed-text-invert">@{account.username}</div>
                                            </div>
                                        </div>
                                        <button 
                                            class="unblock-button"
                                            onclick={() => unblockAccount(account.id)}
                                        >
                                            Unblock
                                        </button>
                                    </div>
                                {/each}
                            </div>
                        {/if}
                    </div>
                {/if}

                {#if selectedTab === 'notifications'}
                    <div class="content-section">
                        <div class="section-header">
                            <h2 class="themed-text">Notification Preferences</h2>
                            <p class="themed-text-invert">Choose which notifications you want to receive</p>
                        </div>

                        <div class="notification-list">
                            <div class="notification-item">
                                <div class="notification-info">
                                    <div class="notification-title themed-text">Likes</div>
                                    <div class="notification-description themed-text-invert">
                                        Get notified when someone likes your posts
                                    </div>
                                </div>
                                <div class="notification-control">
                                    <label class="toggle-switch">
                                        <input 
                                            type="checkbox" 
                                            bind:checked={notificationSettings.likes}
                                            onchange={() => toggleNotification('likes')}
                                        />
                                        <span class="toggle-slider"></span>
                                    </label>
                                </div>
                            </div>

                            <div class="notification-item">
                                <div class="notification-info">
                                    <div class="notification-title themed-text">Reposts</div>
                                    <div class="notification-description themed-text-invert">
                                        Get notified when someone reposts your content
                                    </div>
                                </div>
                                <div class="notification-control">
                                    <label class="toggle-switch">
                                        <input 
                                            type="checkbox" 
                                            bind:checked={notificationSettings.reposts}
                                            onchange={() => toggleNotification('reposts')}
                                        />
                                        <span class="toggle-slider"></span>
                                    </label>
                                </div>
                            </div>

                            <div class="notification-item">
                                <div class="notification-info">
                                    <div class="notification-title themed-text">Follows</div>
                                    <div class="notification-description themed-text-invert">
                                        Get notified when someone follows you
                                    </div>
                                </div>
                                <div class="notification-control">
                                    <label class="toggle-switch">
                                        <input 
                                            type="checkbox" 
                                            bind:checked={notificationSettings.follows}
                                            onchange={() => toggleNotification('follows')}
                                        />
                                        <span class="toggle-slider"></span>
                                    </label>
                                </div>
                            </div>

                            <div class="notification-item">
                                <div class="notification-info">
                                    <div class="notification-title themed-text">Mentions</div>
                                    <div class="notification-description themed-text-invert">
                                        Get notified when someone mentions you in a post
                                    </div>
                                </div>
                                <div class="notification-control">
                                    <label class="toggle-switch">
                                        <input 
                                            type="checkbox" 
                                            bind:checked={notificationSettings.mentions}
                                            onchange={() => toggleNotification('mentions')}
                                        />
                                        <span class="toggle-slider"></span>
                                    </label>
                                </div>
                            </div>

                            <div class="notification-item">
                                <div class="notification-info">
                                    <div class="notification-title themed-text">Community</div>
                                    <div class="notification-description themed-text-invert">
                                        Get notified about community updates and activities
                                    </div>
                                </div>
                                <div class="notification-control">
                                    <label class="toggle-switch">
                                        <input 
                                            type="checkbox" 
                                            bind:checked={notificationSettings.community}
                                            onchange={() => toggleNotification('community')}
                                        />
                                        <span class="toggle-slider"></span>
                                    </label>
                                </div>
                            </div>
                        </div>
                    </div>
                {/if}
            </div>
        </div>
    </div>
</main>

<style lang="scss">
    .main-container {
        width: 52rem;
        min-height: 100vh;
        max-height: 100vh;
        overflow: scroll;
        position: relative;
    }

    .header {
        width: 100%;
        height: 3rem;
        border-bottom: 1px solid rgb(47, 51, 54);
        display: flex;
        align-items: center;
        padding: 0 1rem;
        position: sticky;
        top: 0;
        background: inherit;
        z-index: 10;
    }

    .page-title {
        font-size: 1.25rem;
        font-weight: bold;
    }

    .settings-layout {
        display: flex;
        min-height: calc(100vh - 3rem);
    }

    .settings-nav {
        width: 12rem;
        border-right: 1px solid rgb(47, 51, 54);
        padding: 1rem 0;
        display: flex;
        flex-direction: column;
    }

    .nav-item {
        display: flex;
        align-items: center;
        gap: 0.75rem;
        padding: 0.75rem 1rem;
        border: none;
        background: none;
        color: inherit;
        cursor: pointer;
        font-size: 0.95rem;
        text-align: left;
        transition: background-color 0.2s;

        &:hover {
            background-color: rgba(255, 255, 255, 0.05);
        }

        &.active {
            background-color: rgba(0, 166, 255, 0.1);
            color: #00a6ff;
            border-right: 2px solid #00a6ff;
        }
    }

    .settings-content {
        flex: 1;
        padding: 2rem;
        overflow-y: auto;
    }

    .content-section {
        max-width: 32rem;
    }

    .section-header {
        margin-bottom: 2rem;
    }

    .section-header h2 {
        font-size: 1.5rem;
        font-weight: bold;
        margin: 0 0 0.5rem 0;
    }

    .section-header p {
        margin: 0;
        font-size: 0.95rem;
    }

    .setting-item {
        display: flex;
        justify-content: space-between;
        align-items: flex-start;
        padding: 1.5rem 0;
        border-bottom: 1px solid rgb(47, 51, 54);
        gap: 2rem;

        &.danger {
            border-bottom-color: rgba(239, 68, 68, 0.3);
        }
    }

    .setting-info {
        flex: 1;
    }

    .setting-title {
        font-size: 1rem;
        font-weight: 600;
        margin-bottom: 0.25rem;
    }

    .setting-description {
        font-size: 0.9rem;
        line-height: 1.4;
    }

    .setting-control {
        flex-shrink: 0;
    }

    .privacy-toggle {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        padding: 0.5rem 1rem;
        border: 1px solid rgb(47, 51, 54);
        border-radius: 2rem;
        background: none;
        color: inherit;
        cursor: pointer;
        font-size: 0.9rem;
        transition: all 0.2s;

        &.private {
            background-color: rgba(239, 68, 68, 0.1);
            border-color: #ef4444;
            color: #ef4444;
        }

        &.public {
            background-color: rgba(34, 197, 94, 0.1);
            border-color: #22c55e;
            color: #22c55e;
        }
    }

    .secondary-button {
        padding: 0.5rem 1rem;
        border: 1px solid rgb(47, 51, 54);
        border-radius: 0.5rem;
        background: none;
        color: inherit;
        cursor: pointer;
        font-size: 0.9rem;
        transition: background-color 0.2s;

        &:hover {
            background-color: rgba(255, 255, 255, 0.05);
        }
    }

    .font-size-options,
    .color-options {
        display: flex;
        gap: 0.5rem;
    }

    .font-option,
    .color-option {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        padding: 0.5rem 0.75rem;
        border: 1px solid rgb(47, 51, 54);
        border-radius: 0.5rem;
        background: none;
        color: inherit;
        cursor: pointer;
        font-size: 0.85rem;
        transition: all 0.2s;

        &:hover {
            background-color: rgba(255, 255, 255, 0.05);
        }

        &.active {
            background-color: rgba(0, 166, 255, 0.1);
            border-color: #00a6ff;
            color: #00a6ff;
        }
    }

    .color-preview {
        width: 1rem;
        height: 1rem;
        border-radius: 50%;
        border: 1px solid rgb(47, 51, 54);

        &.default {
            background-color: currentColor;
        }

        &.high-contrast {
            background-color: #ffffff;
        }

        &.blue {
            background-color: #00a6ff;
        }
    }

    .preview-section {
        margin-top: 2rem;
        padding: 1.5rem;
        border: 1px solid rgb(47, 51, 54);
        border-radius: 0.5rem;
        background-color: rgba(255, 255, 255, 0.02);
    }

    .preview-section h3 {
        margin: 0 0 1rem 0;
        font-size: 1.1rem;
        font-weight: 600;
    }

    .preview-text {
        line-height: 1.5;

        &.font-small {
            font-size: 0.85rem;
        }

        &.font-medium {
            font-size: 1rem;
        }

        &.font-large {
            font-size: 1.15rem;
        }

        &.color-high-contrast {
            color: #ffffff;
        }

        &.color-blue {
            color: #00a6ff;
        }
    }

    .danger-zone {
        margin-top: 3rem;
        padding-top: 2rem;
        border-top: 2px solid rgba(239, 68, 68, 0.3);
    }

    .danger-title {
        color: #ef4444;
        font-size: 1.1rem;
        font-weight: 600;
        margin: 0 0 1rem 0;
    }

    .danger-button {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        padding: 0.5rem 1rem;
        background-color: #ef4444;
        color: white;
        border: none;
        border-radius: 0.5rem;
        cursor: pointer;
        font-size: 0.9rem;
        transition: background-color 0.2s;

        &:hover {
            background-color: #dc2626;
        }
    }

    .empty-state {
        text-align: center;
        padding: 3rem 1rem;
    }

    .empty-icon {
        color: #666;
        margin-bottom: 1rem;
    }

    .empty-state h3 {
        margin: 0 0 0.5rem 0;
        font-size: 1.1rem;
        font-weight: 600;
    }

    .empty-state p {
        margin: 0;
        font-size: 0.9rem;
    }

    .blocked-list {
        display: flex;
        flex-direction: column;
        gap: 0;
    }

    .blocked-item {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 1rem 0;
        border-bottom: 1px solid rgb(47, 51, 54);
    }

    .blocked-user-info {
        display: flex;
        align-items: center;
        gap: 0.75rem;
    }

    .blocked-avatar {
        width: 2.5rem;
        height: 2.5rem;
        border-radius: 50%;
        background-color: #ccc;
    }

    .blocked-details {
        display: flex;
        flex-direction: column;
    }

    .blocked-name {
        font-weight: 600;
        font-size: 0.95rem;
    }

    .blocked-username {
        font-size: 0.85rem;
    }

    .unblock-button {
        padding: 0.5rem 1rem;
        background-color: #00a6ff;
        color: white;
        border: none;
        border-radius: 2rem;
        cursor: pointer;
        font-size: 0.85rem;
        font-weight: 600;
        transition: background-color 0.2s;

        &:hover {
            background-color: #0084cc;
        }
    }

    .notification-list {
        display: flex;
        flex-direction: column;
    }

    .notification-item {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 1.5rem 0;
        border-bottom: 1px solid rgb(47, 51, 54);
    }

    .notification-info {
        flex: 1;
    }

    .notification-title {
        font-size: 1rem;
        font-weight: 600;
        margin-bottom: 0.25rem;
    }

    .notification-description {
        font-size: 0.9rem;
        line-height: 1.4;
    }

    .notification-control {
        flex-shrink: 0;
    }

    .toggle-switch {
        position: relative;
        display: inline-block;
        width: 3rem;
        height: 1.5rem;
        cursor: pointer;
    }

    .toggle-switch input {
        opacity: 0;
        width: 0;
        height: 0;
    }

    .toggle-slider {
        position: absolute;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background-color: #ccc;
        border-radius: 1.5rem;
        transition: 0.3s;
    }

    .toggle-slider:before {
        position: absolute;
        content: "";
        height: 1.125rem;
        width: 1.125rem;
        left: 0.1875rem;
        bottom: 0.1875rem;
        background-color: white;
        border-radius: 50%;
        transition: 0.3s;
    }

    input:checked + .toggle-slider {
        background-color: #00a6ff;
    }

    input:checked + .toggle-slider:before {
        transform: translateX(1.5rem);
    }

    @media (max-width: 768px) {
        .main-container {
            width: 100%;
        }

        .settings-layout {
            flex-direction: column;
        }

        .settings-nav {
            width: 100%;
            border-right: none;
            border-bottom: 1px solid rgb(47, 51, 54);
            flex-direction: row;
            overflow-x: auto;
            padding: 0.5rem 0;
        }

        .nav-item {
            white-space: nowrap;
            min-width: fit-content;
            border-right: none;
            border-bottom: 2px solid transparent;

            &.active {
                border-right: none;
                border-bottom-color: #00a6ff;
            }
        }

        .settings-content {
            padding: 1rem;
        }

        .setting-item {
            flex-direction: column;
            align-items: flex-start;
            gap: 1rem;
        }

        .font-size-options,
        .color-options {
            flex-wrap: wrap;
        }
    }
</style>
