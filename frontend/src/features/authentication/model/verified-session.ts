export interface VerifiedApiSession {
  apiBaseUrl: string
  accessToken: string
  signOut: () => void
  /** Called when the API refuses the token in use: only a new sign-in can continue. */
  expire: () => void
}
