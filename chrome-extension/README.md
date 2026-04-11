# Chrome Extension (The Bridge)

GitHub Plugin that injects DevSphere analysis directly into the user's GitHub Pull Request UI.

## Architecture

- **Background Script:** Handles extension lifecycle and events.
- **Content Script:** Injects analysis badges and data into the DOM of `github.com` pages.
- **Popup:** Simple UI for user interaction.
- **Utils:** JWT authentication handling with Chrome Storage.

## Tests

Run tests with `npm run test` (Jest).
