# Auth Service Error Codes Reference

This document serves as the master reference for all structured error codes logged throughout the `auth-core` backend service. These codes are injected into the unified logging and notification pipeline (e.g., Discord, Slack) to instantly highlight exactly where infrastructure or transactional logic failed.

## Prefix Anatomy
Errors are structured as `[SERVICE-MODULE.SUBMODULE]`.
Currently, the service runs as `AUTH`.

---

## 01: Registration Module (`[AUTH-01.XX]`)
Errors occurring during the `POST /api/v1/auth/register` execution flow.

| Code | Location | Description | Likely Cause |
| :--- | :--- | :--- | :--- |
| **`AUTH-01.01`** | `CheckRegistrationRateLimit` | Redis failed to execute counting operations | Redis is down, network partition, or incorrect connection URI |
| **`AUTH-01.02`** | `Register` | Argon2id cryptography hashing failure | Underlying OS lack of entropy, or invalid Argon2 parameters |
| **`AUTH-01.03`** | `Register` | Database transaction failure when creating `User` & `EmailVerification` records | Database offline, unique constraint violation (though email is checked prior), or connection pool exhausted |
| **`AUTH-01.04`** | `Register` | Asynchronous Email dispatcher failed to send the verification link | Invalid SMTP credentials, SMTP provider rate-limiting, or invalid target email domain |

---

## 02: Verification Module (`[AUTH-02.XX]`)
Errors occurring during the `GET /api/v1/auth/verify-email` execution flow.

| Code | Location | Description | Likely Cause |
| :--- | :--- | :--- | :--- |
| **`AUTH-02.01`** | `VerifyEmail` | Database transaction failure when activating the `User` and nullifying the token | Database offline, table locking issues, or race conditions |

---

## 03: Token Management (`[AUTH-03.XX]`)
Errors occurring during runtime token generation and session initiation.

| Code | Location | Description | Likely Cause |
| :--- | :--- | :--- | :--- |
| **`AUTH-03.01`** | `issueTokenResponse` | Database failure when persisting the newly issued `Session` state | Database offline or constraint issues |
| **`AUTH-03.02`** | `createRefreshToken` | Cryptography failure generating secure refresh byte sequence, or database failure persisting it | Host OS entropy exhaustion, or Database offline |
| **`AUTH-03.03`** | `createAccessToken` | JWT Signature failure | Invalid or corrupted ECDSA/RSA private key mounted to the service |

---

## 04: Forgot Password Module (`[AUTH-FORGOT.XX]`)
Errors occurring during the `POST /api/v1/auth/forgot-password` execution flow.

| Code | Location | Description | Likely Cause |
| :--- | :--- | :--- | :--- |
| **`AUTH-FORGOT-01`** | `CheckForgotPasswordRateLimit` | Redis failed to execute counting operations | Redis is down, network partition, or incorrect connection URI |
| **`AUTH-FORGOT-02`** | `ForgotPassword` | Failed to lookup user for forgot password | Database offline or constraint issues |
| **`AUTH-FORGOT-03`** | `ForgotPassword` | Failed to check existing reset token | Database offline or constraint issues |
| **`AUTH-FORGOT-04`** | `ForgotPassword` | Failed to generate reset token | Cryptography failure generating secure reset byte sequence |
| **`AUTH-FORGOT-05`** | `ForgotPassword` | Failed to save reset token | Database offline or constraint issues |
| **`AUTH-FORGOT-06`** | `ForgotPassword` | Failed to send reset password email | Invalid SMTP credentials, SMTP provider rate-limiting, or invalid target email domain |

## 05: Reset Password Module (`[AUTH-RESET.XX]`)
Errors occurring during the `POST /api/v1/auth/password/reset` execution flow.

| Code | Location | Description | Likely Cause |
| :--- | :--- | :--- | :--- |
| **`AUTH-RESET-01`** | `CheckResetPasswordRateLimit` | Redis failed to execute counting operations | Redis is down, network partition, or incorrect connection URI |
| **`AUTH-RESET-02`** | `ResetPassword` | Failed to lookup reset token | Database offline or constraint issues |
| **`AUTH-RESET-03`** | `ResetPassword` | Reset token has expired | Token expired (default 1 hour) |
| **`AUTH-RESET-04`** | `ResetPassword` | Reset token has already been used | Token already used |
| **`AUTH-RESET-05`** | `ResetPassword` | Failed to hash new password | Cryptography failure hashing password |
| **`AUTH-RESET-06`** | `ResetPassword` | Failed to update user password | Database offline or constraint issues |

## Expanding This File
When developing new modules (e.g., `04: Login`, `05: Password Reset`), ensure that you claim a new top-level `[AUTH-XX]` prefix and list the incremental `.XX` steps in order of execution.

---

## Invite Module (`[AUTH-INVITE-XX]`)
Errors occurring during the `POST /api/v1/auth/invite` and `POST /api/v1/auth/accept-invite/complete` execution flows.

| Code | Location | Description | Likely Cause |
| :--- | :--- | :--- | :--- |
| **`AUTH-INVITE-01`** | `InviteUser` | Database transaction failure when creating `User` (Pending) & `EmailVerification` records | Database offline or unique constraint violation |
| **`AUTH-INVITE-02`** | `InviteUser` | Asynchronous Email dispatcher failed to send the invite link | Invalid SMTP credentials, SMTP provider rate-limiting, or invalid target email domain |
| **`AUTH-INVITE-03`** | `RegisterInvited` | Argon2id cryptography hashing failure | Underlying OS lack of entropy, or invalid Argon2 parameters |
| **`AUTH-INVITE-04`** | `RegisterInvited` | Database transaction failure when activating the `User` and nullifying the token | Database offline, table locking issues, or race conditions |

## Refresh Module (`[AUTH-REFRESH-XX]`)
Errors occurring during the `POST /api/v1/auth/token/refresh` execution flow.

| Code | Location | Description | Likely Cause |
| :--- | :--- | :--- | :--- |
| **`AUTH-REFRESH-01`** | `Refresh` | THEFT DETECTED: Refresh token already used | Token reuse detected (replay attack) |
| **`AUTH-REFRESH-02`** | `Refresh` | Asynchronous Email dispatcher failed to send security alert | Invalid SMTP credentials, SMTP provider rate-limiting, or invalid target email domain |
| **`AUTH-REFRESH-03`** | `Refresh` | Theft cleanup transaction failed | Database failure when revoking family or session records |
| **`AUTH-REFRESH-04`** | `Refresh` | Token refresh transaction failed | Database failure during token rotation (old token update or new token insert) |
