export interface VerifiedApiSession {
  apiBaseUrl: string
  accessToken: string
  signOut: () => void
}
