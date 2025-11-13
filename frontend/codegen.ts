import type { CodegenConfig } from "@graphql-codegen/cli";

const config: CodegenConfig = {
  overwrite: true,
  schema: "../backend/internal/graph/*.graphqls",
  documents: "src/**/*.{ts,tsx}",
  ignoreNoDocuments: true,
  generates: {
    "src/gql/": {
      // Use GraphQL Codegen's client preset to define GraphQL documents
      // directly in the codebase and avoid complex plugin configurations.
      preset: "client",
      presetConfig: {
        // Don't generate GraphQL Codegen's `useFragment()` helpers and related
        // types as Apollo Client does not use them.
        fragmentMasking: false,
      },
      config: {
        // Keep the naming as-is to match Apollo Client's generated types
        namingConvention: "keep",
        avoidOptionals: {
          // Use `null` for nullable fields instead of optionals
          field: true,
          // Allow nullable input fields to remain unspecified
          inputValue: false,
        },
        // Use `unknown` instead of `any` for unconfigured scalars
        defaultScalarType: "unknown",
        // Apollo Client always includes `__typename` fields
        nonOptionalTypename: true,
        // Apollo Client doesn't add the `__typename` field to root types so
        // don't generate a type for the `__typename` for root operation types.
        skipTypeNameForRoot: true,
        // Enable fragment masking
        inlineFragmentTypes: "mask",
        customDirectives: {
          // Enable @unmask directive support for Apollo Client
          apolloUnmask: true,
        },
      },
    },
  },
};

export default config;
