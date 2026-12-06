#!/usr/bin/env node
// Bumps the version in mygo.json, commits it and tags the commit, which is
// what .github/workflows/release.yml releases: it checks that the tag is
// "v" and the version, then publishes the build and its updates.
//
//   node tools/bump-version.cjs patch          # 2.0.0 -> 2.0.1
//   node tools/bump-version.cjs minor          # 2.0.0 -> 2.1.0
//   node tools/bump-version.cjs major          # 2.0.0 -> 3.0.0
//   node tools/bump-version.cjs 2.1.0-beta.1   # the version as given
//   node tools/bump-version.cjs 2.0.0          # already the version: tag it
//   node tools/bump-version.cjs patch --push   # and push the tag too
//
// Without --push it prints the push that starts the release.

const { execFileSync } = require("node:child_process");
const fs = require("node:fs");
const path = require("node:path");

const configPath = path.join(__dirname, "..", "mygo.json");

const fail = (message) => {
  console.error(`bump-version: ${message}`);
  process.exit(1);
};

const git = (...args) => execFileSync("git", args, { encoding: "utf8" });

const args = process.argv.slice(2);
const push = args.includes("--push");
const bump = args.filter((arg) => arg !== "--push");

if (bump.length !== 1) {
  fail("usage: node tools/bump-version.cjs <major|minor|patch|version> [--push]");
}

const version = /^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$/;
const config = JSON.parse(fs.readFileSync(configPath, "utf8"));
const current = config.version;

if (typeof current !== "string" || !version.test(current)) {
  fail(`mygo.json has no valid version: ${JSON.stringify(current)}`);
}

const next = (() => {
  const [major, minor, patch] = current.split("-")[0].split(".").map(Number);
  switch (bump[0]) {
    // A prerelease of a version is released as that version.
    case "patch":
      return current.includes("-") ? `${major}.${minor}.${patch}` : `${major}.${minor}.${patch + 1}`;
    case "minor":
      return `${major}.${minor + 1}.0`;
    case "major":
      return `${major + 1}.0.0`;
    default:
      if (!version.test(bump[0])) {
        fail(`${bump[0]} is neither major, minor, patch, nor a version such as 2.1.0`);
      }
      return bump[0];
  }
})();

const tag = `v${next}`;

if (git("tag", "--list", tag).trim() !== "") {
  fail(`${tag} exists already`);
}

if (next === current) {
  // Nothing to bump: tag the commit that holds the version, as the first
  // release of a project does.
  if (git("status", "--porcelain", "--", "mygo.json").trim() !== "") {
    fail(`mygo.json has changes to commit first`);
  }
  git("tag", "-a", tag, "-m", tag);
  console.log(`Tagged ${tag}, the version mygo.json has`);
} else {
  config.version = next;
  fs.writeFileSync(configPath, `${JSON.stringify(config, null, 2)}\n`);

  git("add", "mygo.json");
  git("commit", "--only", "mygo.json", "-m", `chore: release ${tag}`);
  git("tag", "-a", tag, "-m", tag);

  console.log(`${current} -> ${next}, committed and tagged ${tag}`);
}

const pushArgs = ["push", "origin", "HEAD", "--follow-tags"];
if (push) {
  execFileSync("git", pushArgs, { stdio: "inherit" });
  console.log(`Pushed ${tag}: .github/workflows/release.yml releases it`);
} else {
  console.log(`Push it to release: git ${pushArgs.join(" ")}`);
}
