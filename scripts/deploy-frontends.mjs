#!/usr/bin/env node
import { existsSync, readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { resolve } from "node:path";
import {
  PutBucketCorsCommand,
  PutObjectCommand,
  S3Client,
} from "@aws-sdk/client-s3";

const root = resolve(fileURLToPath(new URL("..", import.meta.url)));

const artifacts = [
  {
    key: "auth-admin/auth-admin.js",
    file: resolve(root, "auth/frontend/dist/auth-admin.js"),
  },
  {
    key: "proxy-admin/proxy-admin.js",
    file: resolve(root, "proxy/frontend/dist/proxy-admin.js"),
  },
  {
    key: "auth-login/auth-login.js",
    file: resolve(root, "auth/login-frontend/dist/auth-login.js"),
  },
];

const bucket = process.env.S3_BUCKET || "computer-hearing";
const endpoint = process.env.S3_ENDPOINT || "https://storage.yandexcloud.net";
const region = process.env.S3_REGION || "ru-central1";
const accessKeyId = process.env.AWS_ACCESS_KEY_ID;
const secretAccessKey = process.env.AWS_SECRET_ACCESS_KEY;
const cacheControl = process.env.S3_CACHE_CONTROL || "public, max-age=300";
const acl = process.env.S3_ACL === "none" ? undefined : process.env.S3_ACL || "public-read";
const allowedOrigins = (process.env.S3_ALLOWED_ORIGINS || "https://www.example.com")
  .split(",")
  .map((value) => value.trim())
  .filter(Boolean);

for (const artifact of artifacts) {
  if (!existsSync(artifact.file)) {
    console.error(`missing build artifact: ${artifact.file}`);
    console.error("run `npm run build` first, or use `npm run deploy:frontends`");
    process.exit(1);
  }
}

if (!accessKeyId || !secretAccessKey) {
  console.error("AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY are required");
  process.exit(1);
}

if (allowedOrigins.length === 0) {
  console.error("S3_ALLOWED_ORIGINS must contain at least one origin");
  process.exit(1);
}

const client = new S3Client({
  endpoint,
  region,
  forcePathStyle: true,
  credentials: { accessKeyId, secretAccessKey },
});

async function main() {
  for (const artifact of artifacts) {
    const body = readFileSync(artifact.file);
    await client.send(
      new PutObjectCommand({
        Bucket: bucket,
        Key: artifact.key,
        Body: body,
        ContentType: "application/javascript; charset=utf-8",
        ContentDisposition: "inline",
        CacheControl: cacheControl,
        ...(acl ? { ACL: acl } : {}),
      }),
    );
    console.log(
      `uploaded s3://${bucket}/${artifact.key} (${(body.byteLength / 1024).toFixed(1)} KiB)`,
    );
  }

  await client.send(
    new PutBucketCorsCommand({
      Bucket: bucket,
      CORSConfiguration: {
        CORSRules: [
          {
            AllowedOrigins: allowedOrigins,
            AllowedMethods: ["GET", "HEAD"],
            AllowedHeaders: ["*"],
            ExposeHeaders: ["ETag", "Content-Length"],
            MaxAgeSeconds: 300,
          },
        ],
      },
    }),
  );
  console.log(`bucket CORS updated for ${allowedOrigins.join(", ")}`);
  console.log("frontend bundles are public modules with Cache-Control:", cacheControl);
}

main().catch((error) => {
  console.error("frontend deploy failed:", error);
  process.exit(1);
});
