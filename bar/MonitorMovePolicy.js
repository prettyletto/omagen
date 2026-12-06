.pragma library

function parseVersion(output) {
    let result
    try {
        result = JSON.parse(String(output || ""))
    } catch (error) {
        return null
    }

    if (result === null || typeof result !== "object" || Array.isArray(result))
        return null

    const candidates = [result.version, result.tag]
    for (let index = 0; index < candidates.length; index++) {
        if (typeof candidates[index] !== "string")
            continue

        const match = candidates[index].trim().match(/^[vV]?(\d+)\.(\d+)(?:\.(\d+))?(?:[-+][0-9A-Za-z.-]+)?$/)
        if (!match)
            continue

        return {
            major: parseInt(match[1], 10),
            minor: parseInt(match[2], 10),
            patch: match[3] === undefined ? 0 : parseInt(match[3], 10),
            text: match[0]
        }
    }

    return null
}

function needsLegacyRemap(version) {
    if (!version || typeof version.major !== "number" || typeof version.minor !== "number")
        return false

    return version.major < 0 || (version.major === 0 && version.minor < 57)
}

function evaluateProbe(exitCode, output, truncated) {
    if (exitCode !== 0) {
        return {
            legacyRemapEnabled: false,
            warning: "hyprctl version -j failed with exit code " + String(exitCode)
        }
    }

    if (truncated === true) {
        return {
            legacyRemapEnabled: false,
            warning: "Hyprland version output exceeded the collection limit"
        }
    }

    const version = parseVersion(output)
    if (version === null) {
        return {
            legacyRemapEnabled: false,
            warning: "Hyprland version output was invalid or had no parseable version"
        }
    }

    return {
        legacyRemapEnabled: needsLegacyRemap(version),
        warning: ""
    }
}
