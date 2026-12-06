/*
 * SPDX-License-Identifier: MIT
 * Minimal client for zwlr_virtual_pointer_manager_v1 from wlr-protocols.
 * Protocol copyright 2019 Josef Gajdusek.
 *
 * Permission is hereby granted, free of charge, to any person obtaining a
 * copy of this software and associated documentation files (the "Software"),
 * to deal in the Software without restriction, including without limitation
 * the rights to use, copy, modify, merge, publish, distribute, sublicense,
 * and/or sell copies of the Software, and to permit persons to whom the
 * Software is furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in
 * all copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
 * FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER
 * DEALINGS IN THE SOFTWARE.
 */
#define _GNU_SOURCE
#include <errno.h>
#include <limits.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/un.h>
#include <time.h>
#include <unistd.h>
#include <wayland-client.h>

#define POINTER_READY_DELAY_MS 250u
#define POINTER_TEARDOWN_DELAY_MS 100u

struct wl_interface zwlr_virtual_pointer_v1_interface;
static const struct wl_message pointer_requests[] = {
    {"motion", "uff", NULL},
    {"motion_absolute", "uuuuu", NULL},
    {"button", "uuu", NULL},
    {"axis", "uuf", NULL},
    {"frame", "", NULL},
    {"axis_source", "u", NULL},
    {"axis_stop", "uu", NULL},
    {"axis_discrete", "uufi", NULL},
    {"destroy", "", NULL},
};
struct wl_interface zwlr_virtual_pointer_v1_interface = {
    "zwlr_virtual_pointer_v1", 2, 9, pointer_requests, 0, NULL
};

static const struct wl_interface *manager_create_types[] = {
    &wl_seat_interface, &zwlr_virtual_pointer_v1_interface
};
static const struct wl_message manager_requests[] = {
    {"create_virtual_pointer", "?on", manager_create_types},
    {"destroy", "", NULL},
};
static const struct wl_interface zwlr_virtual_pointer_manager_v1_interface = {
    "zwlr_virtual_pointer_manager_v1", 2, 2, manager_requests, 0, NULL
};

struct probe {
    struct wl_registry *registry;
    struct wl_proxy *manager;
    struct wl_seat *seat;
    uint32_t global_name;
    uint32_t manager_version;
};

static void global_add(void *data, struct wl_registry *registry, uint32_t name,
                       const char *interface, uint32_t version) {
    struct probe *p = data;
    if (strcmp(interface, "wl_seat") == 0 && !p->seat) {
        uint32_t seat_version = version < 7 ? version : 7;
        if (seat_version > 0)
            p->seat = wl_registry_bind(registry, name, &wl_seat_interface, seat_version);
        return;
    }
    if (strcmp(interface, "zwlr_virtual_pointer_manager_v1") != 0 || p->manager)
        return;
    p->global_name = name;
    p->manager_version = version < 2 ? version : 2;
}

static void global_remove(void *data, struct wl_registry *registry, uint32_t name) {
    (void)data; (void)registry; (void)name;
}

static uint32_t now_ms(void) {
    struct timespec ts;
    if (clock_gettime(CLOCK_MONOTONIC, &ts) != 0) return 0;
    return (uint32_t)((uint64_t)ts.tv_sec * 1000u + (uint64_t)ts.tv_nsec / 1000000u);
}

static void usage(const char *argv0) {
    fprintf(stderr, "Usage: %s --runtime-dir PRIVATE_XDG_RUNTIME_DIR --wayland-display WAYLAND_DISPLAY --x X --y Y --width W --height H\n", argv0);
}

int main(int argc, char **argv) {
    const char *runtime = NULL, *display_name = NULL;
    unsigned long values[4] = {0};
    const char *keys[] = {"--x", "--y", "--width", "--height"};
    const char *slots[] = {NULL, NULL, NULL, NULL};
    for (int i = 1; i < argc; ++i) {
        if (!strcmp(argv[i], "--runtime-dir") && i + 1 < argc) runtime = argv[++i];
        else if (!strcmp(argv[i], "--wayland-display") && i + 1 < argc) display_name = argv[++i];
        else {
            int found = 0;
            for (int k = 0; k < 4; ++k) if (!strcmp(argv[i], keys[k]) && i + 1 < argc) {
                slots[k] = (const char *)argv[++i]; found = 1; break;
            }
            if (!found) { usage(argv[0]); return 2; }
        }
    }
    if (!runtime || !display_name || runtime[0] != '/' || !*display_name ||
        strchr(display_name, '/') || !strcmp(display_name, ".") || !strcmp(display_name, "..")) {
        usage(argv[0]); return 2;
    }
    for (int k = 0; k < 4; ++k) {
        char *end = NULL;
        if (!slots[k]) { usage(argv[0]); return 2; }
        errno = 0; values[k] = strtoul(slots[k], &end, 10);
        if (errno || !end || *end || values[k] > UINT32_MAX || (k >= 2 && values[k] == 0)) {
            fprintf(stderr, "Invalid coordinate or extent: %s\n", keys[k]); return 2;
        }
    }
    if (values[0] >= values[2] || values[1] >= values[3]) {
        fprintf(stderr, "Coordinates must be inside the supplied extents.\n"); return 2;
    }
    struct stat st;
    if (stat(runtime, &st) || !S_ISDIR(st.st_mode) || st.st_uid != geteuid() || (st.st_mode & 0077)) {
        fprintf(stderr, "Refusing non-private runtime directory (must be owned by caller and mode 0700).\n"); return 2;
    }
    char socket_path[PATH_MAX];
    if (snprintf(socket_path, sizeof(socket_path), "%s/%s", runtime, display_name) >= (int)sizeof(socket_path)) {
        fprintf(stderr, "Wayland socket path too long.\n"); return 2;
    }
    struct stat sock;
    if (lstat(socket_path, &sock) || !S_ISSOCK(sock.st_mode)) {
        fprintf(stderr, "Explicit private Wayland socket is unavailable.\n"); return 2;
    }

    /* Do not let wl_display_connect consult ambient variables: open the exact socket. */
    int fd = socket(AF_UNIX, SOCK_STREAM | SOCK_CLOEXEC, 0);
    if (fd < 0) { perror("socket"); return 2; }
    struct sockaddr_un addr = {.sun_family = AF_UNIX};
    if (strlen(socket_path) >= sizeof(addr.sun_path)) { close(fd); fprintf(stderr, "Wayland socket path too long.\n"); return 2; }
    strcpy(addr.sun_path, socket_path);
    if (connect(fd, (struct sockaddr *)&addr, sizeof(addr)) != 0) { perror("connect private Wayland socket"); close(fd); return 2; }
    struct wl_display *display = wl_display_connect_to_fd(fd);
    if (!display) { fprintf(stderr, "Could not connect to explicit private Wayland socket.\n"); close(fd); return 2; }

    struct probe p = {0};
    p.registry = wl_display_get_registry(display);
    static const struct wl_registry_listener listener = {global_add, global_remove};
    if (!p.registry || wl_registry_add_listener(p.registry, &listener, &p) || wl_display_roundtrip(display) < 0) {
        fprintf(stderr, "Could not enumerate private Wayland globals.\n"); wl_display_disconnect(display); return 2;
    }
    if (!p.manager_version) {
        fprintf(stderr, "Private compositor does not advertise zwlr_virtual_pointer_manager_v1.\n");
        wl_display_disconnect(display); return 3;
    }
    p.manager = wl_proxy_marshal_flags((struct wl_proxy *)p.registry, 0,
        &zwlr_virtual_pointer_manager_v1_interface, p.manager_version, 0,
        p.global_name, "zwlr_virtual_pointer_manager_v1", p.manager_version, NULL);
    if (!p.manager) { fprintf(stderr, "Could not bind private virtual-pointer manager.\n"); wl_display_disconnect(display); return 2; }
    if (!p.seat) { fprintf(stderr, "Private compositor does not advertise a wl_seat.\n"); wl_display_disconnect(display); return 3; }
    struct wl_proxy *pointer = wl_proxy_marshal_flags(p.manager, 0,
        &zwlr_virtual_pointer_v1_interface, p.manager_version, 0, p.seat);
    if (!pointer) { fprintf(stderr, "Could not create private virtual pointer.\n"); wl_display_disconnect(display); return 2; }
    /* Let Wayland clients process the seat capability transition and bind wl_pointer. */
    if (wl_display_roundtrip(display) < 0) { fprintf(stderr, "Private virtual-pointer setup failed.\n"); wl_display_disconnect(display); return 2; }
    struct timespec pointer_ready_delay = {
        .tv_sec = POINTER_READY_DELAY_MS / 1000u,
        .tv_nsec = (long)(POINTER_READY_DELAY_MS % 1000u) * 1000000L
    };
    nanosleep(&pointer_ready_delay, NULL);
    uint32_t t = now_ms();
    uint32_t prime_x = values[0] > 0 ? (uint32_t)values[0] - 1u : (uint32_t)values[0] + 1u;
    wl_proxy_marshal_flags(pointer, 1, NULL, p.manager_version, 0, t,
        prime_x, (uint32_t)values[1], (uint32_t)values[2], (uint32_t)values[3]);
    wl_proxy_marshal_flags(pointer, 4, NULL, p.manager_version, 0);
    if (wl_display_roundtrip(display) < 0) { fprintf(stderr, "Private virtual-pointer priming motion failed.\n"); wl_display_disconnect(display); return 2; }
    wl_proxy_marshal_flags(pointer, 1, NULL, p.manager_version, 0, t + 1u,
        (uint32_t)values[0], (uint32_t)values[1], (uint32_t)values[2], (uint32_t)values[3]);
    wl_proxy_marshal_flags(pointer, 4, NULL, p.manager_version, 0);
    if (wl_display_roundtrip(display) < 0) { fprintf(stderr, "Private virtual-pointer motion failed.\n"); wl_display_disconnect(display); return 2; }
    wl_proxy_marshal_flags(pointer, 2, NULL, p.manager_version, 0, t + 2u, 0x110u, 1u);
    wl_proxy_marshal_flags(pointer, 4, NULL, p.manager_version, 0);
    if (wl_display_roundtrip(display) < 0) { fprintf(stderr, "Private virtual-pointer press failed.\n"); wl_display_disconnect(display); return 2; }
    struct timespec click_delay = {.tv_sec = 0, .tv_nsec = 75000000};
    nanosleep(&click_delay, NULL);
    wl_proxy_marshal_flags(pointer, 2, NULL, p.manager_version, 0, t + 3u, 0x110u, 0u);
    wl_proxy_marshal_flags(pointer, 4, NULL, p.manager_version, 0);
    if (wl_display_roundtrip(display) < 0) { fprintf(stderr, "Private virtual-pointer request failed.\n"); wl_display_disconnect(display); return 2; }
    struct timespec pointer_teardown_delay = {
        .tv_sec = POINTER_TEARDOWN_DELAY_MS / 1000u,
        .tv_nsec = (long)(POINTER_TEARDOWN_DELAY_MS % 1000u) * 1000000L
    };
    nanosleep(&pointer_teardown_delay, NULL);
    wl_proxy_marshal_flags(pointer, 8, NULL, p.manager_version, WL_MARSHAL_FLAG_DESTROY);
    wl_proxy_marshal_flags(p.manager, 1, NULL, p.manager_version, WL_MARSHAL_FLAG_DESTROY);
    wl_display_roundtrip(display);
    wl_display_disconnect(display);
    printf("{\"status\":\"SENT\",\"route\":\"zwlr_virtual_pointer_manager_v1\",\"absolute_motion\":true,\"motion_prime\":true,\"left_press_release\":true,\"pointer_ready_delay_ms\":%u,\"pointer_teardown_delay_ms\":%u,\"fixture_observed\":false}\n",
        POINTER_READY_DELAY_MS, POINTER_TEARDOWN_DELAY_MS);
    return 0;
}
