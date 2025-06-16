<script lang="ts">
    import { Check, Crown, Shield, Star, Upload, X } from "lucide-svelte";
    import { onMount } from "svelte";
    import { getUserByToken, type GetUserByTokenResponse } from "../lib/users";

    let userData = $state<GetUserByTokenResponse | null>(null);
    let showVerificationForm = $state(false);
    let isSubmitting = $state(false);
    let submissionSuccess = $state(false);

    // Form fields
    let nationalId = $state("");
    let verificationReason = $state("");
    let facePhotoFile = $state<File | null>(null);
    let facePhotoPreview = $state<string | null>(null);
    let fileInput = $state<HTMLInputElement | null>(null);

    // Form validation
    let errors = $state<{
        nationalId?: string;
        verificationReason?: string;
        facePhoto?: string;
    }>({});

    onMount(async () => {
        userData = await getUserByToken();
    });

    function handleFileSelect(event: Event) {
        const input = event.target as HTMLInputElement;
        if (input.files && input.files[0]) {
            const file = input.files[0];

            // Validate file type and size
            if (!file.type.startsWith("image/")) {
                errors.facePhoto = "Please select a valid image file";
                return;
            }

            if (file.size > 5 * 1024 * 1024) {
                // 5MB limit
                errors.facePhoto = "Image size must be less than 5MB";
                return;
            }

            facePhotoFile = file;
            facePhotoPreview = URL.createObjectURL(file);
            errors.facePhoto = undefined;
        }
    }

    function openFilePicker() {
        if (fileInput) {
            fileInput.click();
        }
    }

    function removePhoto() {
        facePhotoFile = null;
        if (facePhotoPreview) {
            URL.revokeObjectURL(facePhotoPreview);
            facePhotoPreview = null;
        }
        if (fileInput) {
            fileInput.value = "";
        }
    }

    function validateForm(): boolean {
        const newErrors: typeof errors = {};

        if (!nationalId.trim()) {
            newErrors.nationalId = "National ID is required";
        } else if (nationalId.length < 8) {
            newErrors.nationalId = "National ID must be at least 8 characters";
        }

        if (!verificationReason.trim()) {
            newErrors.verificationReason = "Verification reason is required";
        } else if (verificationReason.length < 20) {
            newErrors.verificationReason =
                "Please provide a more detailed reason (minimum 20 characters)";
        }

        if (!facePhotoFile) {
            newErrors.facePhoto = "Face photo is required for verification";
        }

        errors = newErrors;
        return Object.keys(newErrors).length === 0;
    }

    async function handleSubmit(event: Event) {
        event.preventDefault();
        if (!validateForm()) return;

        isSubmitting = true;

        try {
            // Simulate API call delay
            await new Promise((resolve) => setTimeout(resolve, 2000));

            // Here you would normally send the data to your backend
            // For security, the national ID should be encrypted before sending
            console.log("Premium verification submitted:", {
                nationalId: "***ENCRYPTED***", // Never log actual ID
                verificationReason,
                facePhoto: facePhotoFile?.name,
            });

            submissionSuccess = true;
            showVerificationForm = false;

            // Reset form
            nationalId = "";
            verificationReason = "";
            removePhoto();
            errors = {};
        } catch (error) {
            console.error("Failed to submit verification:", error);
            // Handle error appropriately
        } finally {
            isSubmitting = false;
        }
    }

    function startVerification() {
        showVerificationForm = true;
        submissionSuccess = false;
    }
</script>

<main>
    <div class="main-container hide-scrollbar">
        <div class="header">
            <h1 class="page-title themed-text">Premium</h1>
        </div>

        {#if userData?.isPremium}
            <!-- Already Premium User -->
            <div class="premium-status">
                <div class="status-card themed-background pale-border">
                    <div class="status-header">
                        <Crown class="crown-icon" size={32} />
                        <h2 class="themed-text">You're Premium!</h2>
                    </div>
                    <p class="themed-text-invert">
                        Thank you for being a premium member. Enjoy your
                        verified status and exclusive features!
                    </p>
                    <div class="premium-badge">
                        <Check class="check-icon" size={16} />
                        <span class="themed-text">Verified Account</span>
                    </div>
                </div>
            </div>
        {:else}
            <!-- Premium Benefits Section -->
            <div class="benefits-section">
                <div class="hero-card themed-background pale-border">
                    <div class="hero-content">
                        <Crown class="hero-crown" size={48} />
                        <h2 class="hero-title themed-text">
                            Get Verified on AY
                        </h2>
                        <p class="hero-subtitle themed-text-invert">
                            Stand out with a blue checkmark and gain increased
                            recognition in the community
                        </p>
                    </div>
                </div>

                <div class="benefits-grid">
                    <div class="benefit-card themed-background pale-border">
                        <Check class="benefit-icon" size={24} />
                        <h3 class="themed-text">Blue Checkmark</h3>
                        <p class="themed-text-invert">
                            Get the coveted blue verification badge next to your
                            name
                        </p>
                    </div>

                    <div class="benefit-card themed-background pale-border">
                        <Star class="benefit-icon" size={24} />
                        <h3 class="themed-text">Increased Visibility</h3>
                        <p class="themed-text-invert">
                            Your posts get priority placement in feeds and
                            search results
                        </p>
                    </div>

                    <div class="benefit-card themed-background pale-border">
                        <Shield class="benefit-icon" size={24} />
                        <h3 class="themed-text">Enhanced Trust</h3>
                        <p class="themed-text-invert">
                            Build credibility with other users through verified
                            status
                        </p>
                    </div>
                </div>
            </div>

            <!-- Verification Process -->
            <div class="verification-section">
                <div class="process-card themed-background pale-border">
                    <h3 class="themed-text">Verification Process</h3>
                    <div class="process-steps">
                        <div class="step">
                            <div class="step-number">1</div>
                            <div class="step-content">
                                <h4 class="themed-text">Submit Application</h4>
                                <p class="themed-text-invert">
                                    Provide your national ID, verification
                                    reason, and photo
                                </p>
                            </div>
                        </div>
                        <div class="step">
                            <div class="step-number">2</div>
                            <div class="step-content">
                                <h4 class="themed-text">Admin Review</h4>
                                <p class="themed-text-invert">
                                    Our team will review your application within
                                    3-5 business days
                                </p>
                            </div>
                        </div>
                        <div class="step">
                            <div class="step-number">3</div>
                            <div class="step-content">
                                <h4 class="themed-text">Get Verified</h4>
                                <p class="themed-text-invert">
                                    Once approved, you'll receive your blue
                                    checkmark
                                </p>
                            </div>
                        </div>
                    </div>
                </div>

                {#if submissionSuccess}
                    <div class="success-message themed-background pale-border">
                        <Check class="success-icon" size={24} />
                        <div>
                            <h3 class="themed-text">Application Submitted!</h3>
                            <p class="themed-text-invert">
                                Your verification request has been submitted
                                successfully. You'll receive a notification once
                                it's reviewed.
                            </p>
                        </div>
                    </div>
                {:else}
                    <div class="action-section">
                        <button
                            class="verify-button blue-button"
                            onclick={startVerification}
                        >
                            Apply for Verification
                        </button>
                    </div>
                {/if}
            </div>
        {/if}

        <!-- Verification Form Modal -->
        {#if showVerificationForm}
            <div
                class="modal-overlay"
                onclick={() => (showVerificationForm = false)}
                role="button"
                tabindex="0"
                onkeypress={(e) =>
                    e.key === "Enter" && (showVerificationForm = false)}
            ></div>
            <div class="modal themed-text themed-background">
                <div class="modal-header">
                    <h2>Verification Application</h2>
                    <button
                        class="close-button"
                        onclick={() => (showVerificationForm = false)}
                        aria-label="Close"
                    >
                        <X size={20} />
                    </button>
                </div>

                <div class="modal-content">
                    <div class="security-notice">
                        <Shield size={20} />
                        <p>
                            Your personal information is encrypted and securely
                            stored. We only use this data for verification
                            purposes.
                        </p>
                    </div>

                    <form onsubmit={handleSubmit}>
                        <div class="form-group">
                            <label for="nationalId" class="form-label"
                                >National Identity Card Number *</label
                            >
                            <input
                                id="nationalId"
                                type="text"
                                bind:value={nationalId}
                                class="form-input themed-background themed-text-invert"
                                placeholder="Enter your national ID number"
                                class:error={errors.nationalId}
                            />
                            {#if errors.nationalId}
                                <span class="error-message"
                                    >{errors.nationalId}</span
                                >
                            {/if}
                        </div>

                        <div class="form-group">
                            <label for="reason" class="form-label"
                                >Reason for Verification *</label
                            >
                            <textarea
                                id="reason"
                                bind:value={verificationReason}
                                class="form-textarea themed-background themed-text-invert"
                                placeholder="Please explain why you want to be verified (e.g., public figure, business owner, content creator, etc.)"
                                rows="4"
                                class:error={errors.verificationReason}
                            ></textarea>
                            <div class="character-count">
                                {verificationReason.length}/500
                            </div>
                            {#if errors.verificationReason}
                                <span class="error-message"
                                    >{errors.verificationReason}</span
                                >
                            {/if}
                        </div>

                        <div class="form-group">
                            <label for="facePhoto" class="form-label"
                                >Face Photo for Verification *</label
                            >
                            <div class="photo-upload-area">
                                {#if facePhotoPreview}
                                    <div class="photo-preview">
                                        <img
                                            src={facePhotoPreview ||
                                                "/placeholder.svg"}
                                            alt="Face verification"
                                            class="preview-image"
                                        />
                                        <button
                                            type="button"
                                            class="remove-photo-button"
                                            onclick={removePhoto}
                                            aria-label="Remove photo"
                                        >
                                            <X size={16} />
                                        </button>
                                    </div>
                                {:else}
                                    <div
                                        class="upload-placeholder"
                                        onclick={openFilePicker}
                                        role="button"
                                        tabindex="0"
                                        onkeypress={(e) =>
                                            e.key === "Enter" &&
                                            openFilePicker()}
                                    >
                                        <Upload size={32} />
                                        <p>Click to upload your face photo</p>
                                        <span class="upload-hint"
                                            >JPG, PNG up to 5MB</span
                                        >
                                    </div>
                                {/if}
                                <input
                                    type="file"
                                    accept="image/*"
                                    bind:this={fileInput}
                                    onchange={handleFileSelect}
                                    class="hidden"
                                    id="facePhoto"
                                />
                            </div>
                            {#if errors.facePhoto}
                                <span class="error-message"
                                    >{errors.facePhoto}</span
                                >
                            {/if}
                        </div>

                        <div class="form-actions">
                            <button
                                type="button"
                                class="cancel-button"
                                onclick={() => (showVerificationForm = false)}
                            >
                                Cancel
                            </button>
                            <button
                                type="submit"
                                class="submit-button blue-button"
                                disabled={isSubmitting}
                            >
                                {#if isSubmitting}
                                    Submitting...
                                {:else}
                                    Submit Application
                                {/if}
                            </button>
                        </div>
                    </form>
                </div>
            </div>
        {/if}
    </div>
</main>

<style lang="scss">
    .main-container {
        width: 36rem;
        min-height: 100vh;
        max-height: 100vh;
        overflow: scroll;
        position: relative;
        padding: 0 1rem;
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

    .premium-status {
        padding: 2rem 0;
    }

    .status-card {
        padding: 2rem;
        border-radius: 1rem;
        text-align: center;
    }

    .status-header {
        display: flex;
        flex-direction: column;
        align-items: center;
        gap: 1rem;
        margin-bottom: 1rem;
    }

    .premium-badge {
        display: inline-flex;
        align-items: center;
        gap: 0.5rem;
        background-color: #00a6ff;
        color: white;
        padding: 0.5rem 1rem;
        border-radius: 2rem;
        margin-top: 1rem;
    }

    .benefits-section {
        padding: 2rem 0;
    }

    .hero-card {
        padding: 2rem;
        border-radius: 1rem;
        text-align: center;
        margin-bottom: 2rem;
    }

    .hero-content {
        display: flex;
        flex-direction: column;
        align-items: center;
        gap: 1rem;
    }

    .hero-title {
        font-size: 1.5rem;
        font-weight: bold;
        margin: 0;
    }

    .hero-subtitle {
        font-size: 1rem;
        margin: 0;
        max-width: 24rem;
    }

    .benefits-grid {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
        gap: 1rem;
        margin-bottom: 2rem;
    }

    .benefit-card {
        padding: 1.5rem;
        border-radius: 1rem;
        text-align: center;
    }

    .benefit-card h3 {
        margin: 0 0 0.5rem 0;
        font-size: 1.1rem;
        font-weight: bold;
    }

    .benefit-card p {
        margin: 0;
        font-size: 0.9rem;
    }

    .verification-section {
        padding-bottom: 2rem;
    }

    .process-card {
        padding: 2rem;
        border-radius: 1rem;
        margin-bottom: 2rem;
    }

    .process-card h3 {
        margin: 0 0 1.5rem 0;
        font-size: 1.2rem;
        font-weight: bold;
    }

    .process-steps {
        display: flex;
        flex-direction: column;
        gap: 1.5rem;
    }

    .step {
        display: flex;
        gap: 1rem;
        align-items: flex-start;
    }

    .step-number {
        width: 2rem;
        height: 2rem;
        background-color: #00a6ff;
        color: white;
        border-radius: 50%;
        display: flex;
        align-items: center;
        justify-content: center;
        font-weight: bold;
        flex-shrink: 0;
    }

    .step-content h4 {
        margin: 0 0 0.5rem 0;
        font-size: 1rem;
        font-weight: bold;
    }

    .step-content p {
        margin: 0;
        font-size: 0.9rem;
    }

    .success-message {
        display: flex;
        align-items: center;
        gap: 1rem;
        padding: 1.5rem;
        border-radius: 1rem;
        margin-bottom: 2rem;
        border-left: 4px solid #22c55e;
    }

    .success-message h3 {
        margin: 0 0 0.5rem 0;
        color: #22c55e;
    }

    .success-message p {
        margin: 0;
    }

    .action-section {
        text-align: center;
    }

    .verify-button {
        padding: 1rem 2rem;
        font-size: 1.1rem;
        font-weight: bold;
    }

    .modal-overlay {
        position: fixed;
        top: 0;
        left: 0;
        width: 100%;
        height: 100%;
        background-color: rgba(0, 0, 0, 0.5);
        z-index: 1000;
    }

    .modal {
        position: fixed;
        top: 50%;
        left: 50%;
        transform: translate(-50%, -50%);
        width: 90%;
        max-width: 32rem;
        max-height: 90vh;
        overflow-y: auto;
        border-radius: 1rem;
        z-index: 1001;
        box-shadow: 0 2px 20px rgba(0, 0, 0, 0.3);
    }

    .modal-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 1.5rem;
        border-bottom: 1px solid rgb(47, 51, 54);
    }

    .modal-header h2 {
        margin: 0;
        font-size: 1.25rem;
        font-weight: bold;
    }

    .close-button {
        background: none;
        border: none;
        cursor: pointer;
        padding: 0.5rem;
        border-radius: 0.5rem;
        color: inherit;
    }

    .modal-content {
        padding: 1.5rem;
    }

    .security-notice {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        background-color: rgba(0, 166, 255, 0.1);
        border: 1px solid rgba(0, 166, 255, 0.3);
        border-radius: 0.5rem;
        padding: 1rem;
        margin-bottom: 1.5rem;
        font-size: 0.9rem;
    }

    .security-notice :global(svg) {
        color: #00a6ff;
        flex-shrink: 0;
    }

    .form-group {
        margin-bottom: 1.5rem;
    }

    .form-label {
        display: block;
        margin-bottom: 0.5rem;
        font-weight: 600;
        font-size: 0.9rem;
    }

    .form-input,
    .form-textarea {
        width: 100%;
        padding: 0.75rem;
        border: 1px solid rgb(47, 51, 54);
        border-radius: 0.5rem;
        font-size: 1rem;
        font-family: inherit;
        box-sizing: border-box;
        transition: border-color 0.2s;

        &:focus {
            outline: none;
            border-color: #00a6ff;
            box-shadow: 0 0 0 2px rgba(0, 166, 255, 0.2);
        }

        &.error {
            border-color: #ef4444;
        }
    }

    .form-textarea {
        resize: vertical;
        min-height: 6rem;
    }

    .character-count {
        text-align: right;
        font-size: 0.8rem;
        color: #666;
        margin-top: 0.25rem;
    }

    .error-message {
        display: block;
        color: #ef4444;
        font-size: 0.8rem;
        margin-top: 0.25rem;
    }

    .photo-upload-area {
        border: 2px dashed rgb(47, 51, 54);
        border-radius: 0.5rem;
        padding: 1rem;
        text-align: center;
        transition: border-color 0.2s;

        &:hover {
            border-color: #00a6ff;
        }
    }

    .upload-placeholder {
        cursor: pointer;
        padding: 2rem;
        color: #666;
    }

    .upload-placeholder :global(svg) {
        color: #00a6ff;
        margin-bottom: 1rem;
    }

    .upload-placeholder p {
        margin: 0 0 0.5rem 0;
        font-weight: 600;
    }

    .upload-hint {
        font-size: 0.8rem;
        color: #888;
    }

    .photo-preview {
        position: relative;
        display: inline-block;
    }

    .preview-image {
        width: 8rem;
        height: 8rem;
        object-fit: cover;
        border-radius: 0.5rem;
    }

    .remove-photo-button {
        position: absolute;
        top: -0.5rem;
        right: -0.5rem;
        background-color: #ef4444;
        color: white;
        border: none;
        border-radius: 50%;
        width: 1.5rem;
        height: 1.5rem;
        display: flex;
        align-items: center;
        justify-content: center;
        cursor: pointer;
    }

    .form-actions {
        display: flex;
        gap: 1rem;
        justify-content: flex-end;
        margin-top: 2rem;
        padding-top: 1rem;
        border-top: 1px solid rgb(47, 51, 54);
    }

    .cancel-button {
        padding: 0.75rem 1.5rem;
        border: 1px solid rgb(47, 51, 54);
        background: none;
        color: inherit;
        border-radius: 0.5rem;
        cursor: pointer;
        font-family: inherit;
    }

    .submit-button {
        padding: 0.75rem 1.5rem;
        font-weight: bold;

        &:disabled {
            opacity: 0.6;
            cursor: not-allowed;
        }
    }

    .hidden {
        display: none;
    }

    @media (max-width: 768px) {
        .main-container {
            width: 100%;
            padding: 0 0.5rem;
        }

        .modal {
            width: 95%;
            max-width: none;
        }

        .benefits-grid {
            grid-template-columns: 1fr;
        }

        .process-steps {
            gap: 1rem;
        }

        .step {
            flex-direction: column;
            text-align: center;
        }

        .form-actions {
            flex-direction: column;
        }
    }
</style>
