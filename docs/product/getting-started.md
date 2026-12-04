# Getting started

Omagen is designed to take you from an image to a usable Omarchy theme in a
few deliberate steps. You can stop at any preview stage without committing the
result to your permanent themes.

## Requirements

- Omarchy Quattro
- Hyprland
- Quickshell
- Linux x86_64 for the bundled backend

Omagen detects optional Demo applications at runtime. A missing editor,
terminal, monitor, or file manager does not prevent theme generation; a useful
fallback is selected instead.

## Install

Install the stable repository with Omarchy's plugin manager, then run the
bundled package installer once:

```zsh
omarchy plugin add https://github.com/prettyletto/omagen.git --enable --yes && \
  "$HOME/.config/omarchy/plugins/pretty.omagen/install.sh" --bar-only
```

The plugin manager installs the repository's root `pretty.omagen` package. The
second command installs the separate `pretty.omagen.bar` package from the same
repository checkout. This uses the checked-in backend, so Go is not required.
The full-bar package is installed but not selected; the native Quattro bar
remains active until you choose a full-bar preset in Omagen.

After updating the plugin with `omarchy plugin update pretty.omagen --yes`, run
`"$HOME/.config/omarchy/plugins/pretty.omagen/install.sh" --bar-only` again to
synchronize the full-bar package.

## First launch

1. Open the Omagen widget from the Quattro bar.
2. Choose an image.
3. Review the six palette directions.
4. Select a direction and open Live Canvas.
5. Use **Test live**, **Demo**, or **Apply theme**.

Choose **Fast** for the shortest path. Choose **In-depth** when you want to
shape Window, Shell, Bar, Animation, or Look & Feel behavior before applying.

## Visual setup walkthrough

The following walkthrough shows the complete setup path using one source image
on workspace 5. It is a product tour, not a requirement to follow every step:
choose an image, select a workflow, generate a palette, preview the result,
open optional styling and Demo surfaces, then finish or restore the session.

### 1. Open setup and choose an image

![Omagen setup screen](assets/screenshots/setup-v2/setup-02-setup.png)

![Choose an image](assets/screenshots/setup-v2/setup-03-image-chooser.png)

![Selected source image](assets/screenshots/setup-v2/setup-04-image-selected.png)

### 2. Choose a workflow and palette direction

![Fast or In-depth workflow choice](assets/screenshots/setup-v2/setup-05-workflow-choice.png)

![Generated palette directions](assets/screenshots/setup-v2/setup-06-palette-generated.png)

![Balanced palette direction selected](assets/screenshots/setup-v2/setup-07-palette-balanced.png)

### 3. Preview optional styling

![Look and Feel presets](assets/screenshots/setup-v2/setup-08-look-feel-presets.png)

![Glass Blur preset](assets/screenshots/setup-v2/setup-09-glass-blur.png)

![Advanced styling controls](assets/screenshots/setup-v2/setup-10-advanced.png)

### 4. Inspect Demo and finish

![Demo Studio](assets/screenshots/setup-v2/setup-11-demo-studio.png)

![Focused Window Demo](assets/screenshots/setup-v2/setup-12-window-demo.png)

![Finish and review](assets/screenshots/setup-v2/setup-13-finish-review.png)

For the meaning of Preview, Test live, Demo, Apply, Cancel, and Quit, continue
with the [product workflow guide](workflow.md). For ownership and interrupted
sessions, see [recovery and rollback](recovery.md).

## Remove

```sh
"${XDG_CONFIG_HOME:-$HOME/.config}/omarchy/plugins/pretty.omagen/uninstall.sh"
```

The uninstaller recovers any active session before asking Omarchy to remove
the overlay and separate full-bar packages. If recovery cannot be verified,
it stops and leaves the backend and session state available. It removes
Omagen-owned settings, state, cache, and marked runtime integrations, while
preserving permanent themes and unrelated user resources. Omarchy manages its
plugin references in `shell.json`. Do not use `omarchy plugin remove` first;
that can delete the recovery backend before the session is restored. See
[recovery](recovery.md) for details about restoring an active session.

For exact-commit tester installation and developer checkout workflows, see the
[developer installation guide](../development.md).
