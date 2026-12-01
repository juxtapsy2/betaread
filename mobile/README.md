# Mobile App (Expo)

React Native + TypeScript + Expo with Expo Router. Talks only to the Go backend API.

## Setup

```bash
cp .env.example .env   # set EXPO_PUBLIC_API_URL (LAN IP for physical devices)
npm install
npx expo start
```

`EXPO_PUBLIC_API_URL` is required; the app reports a configuration error instead of silently falling back to a hardcoded URL.

## Layout

```text
src/app/        Expo Router screens (_layout, index)
src/api/        API client layer (typed fetch wrapper)
src/hooks/      shared hooks (useHealth)
src/theme/      colors/spacing tokens
src/types/      shared types
```

## Commands

```bash
npx tsc --noEmit   # strict typecheck
npx expo lint      # lint
npx jest           # unit tests (API client)
npx expo start     # dev server
```

See `AGENTS.md` in this directory for Expo-specific rules (SDK 58: prefer `npx expo install`, verify against versioned docs).
