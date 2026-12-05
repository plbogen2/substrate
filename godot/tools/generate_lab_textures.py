import os
import numpy as np
from PIL import Image, ImageDraw, ImageFont, ImageFilter

TEX_DIR = r"C:\Users\plbog\github\substrate\godot\assets\textures"
os.makedirs(TEX_DIR, exist_ok=True)
RNG = np.random.default_rng(42)

def save_img(arr, name, mode="RGB"):
    img = Image.fromarray(np.clip(arr, 0, 255).astype(np.uint8), mode=mode)
    img.save(os.path.join(TEX_DIR, name))

def make_raised_floor():
    # 512x512 HPL anti-static speckled tile with crisp border seam
    n = 512
    base = np.full((n, n, 3), [76, 82, 90], dtype=np.float32)
    speck = RNG.normal(0, 8.0, (n, n, 1))
    fine = RNG.choice([-18.0, 0.0, 16.0], size=(n, n, 1), p=[0.08, 0.84, 0.08])
    col = base + speck + fine
    # Tile seam border (4px dark recessed aluminum edge)
    col[:5, :, :] = [28, 32, 36]
    col[-5:, :, :] = [28, 32, 36]
    col[:, :5, :] = [28, 32, 36]
    col[:, -5:, :] = [28, 32, 36]
    save_img(col, "floor_hpl_albedo.png")

    rough = np.full((n, n), 148, dtype=np.float32) + RNG.normal(0, 10, (n, n))
    rough[:5, :] = 210
    rough[-5:, :] = 210
    rough[:, :5] = 210
    rough[:, -5:] = 210
    save_img(rough, "floor_hpl_roughness.png", mode="L")

def make_walnut_desk():
    w, h = 512, 512
    y = np.linspace(0, 18 * np.pi, h)[:, None]
    x = np.linspace(0, 4 * np.pi, w)[None, :]
    grain = np.sin(x * 3.0 + np.sin(y * 0.5) * 1.8) * 0.5 + 0.5
    fine = RNG.normal(0, 0.06, (h, w))
    t = np.clip(grain * 0.75 + fine, 0.0, 1.0)
    r = 44 + t * 38
    g = 28 + t * 24
    b = 18 + t * 14
    arr = np.stack([r, g, b], axis=-1)
    save_img(arr, "walnut_desk_albedo.png")
    rough = 115 + (1.0 - t) * 45
    save_img(rough, "walnut_desk_roughness.png", mode="L")

def make_wall_plaster():
    n = 512
    base = np.full((n, n, 3), [182, 186, 190], dtype=np.float32)
    noise = RNG.normal(0, 4.5, (n, n, 1))
    save_img(base + noise, "wall_plaster_albedo.png")

def make_server_front_2u():
    # 512x128 Dell PowerEdge R750 2U front faceplate: 8x 2.5" NVMe drive bays + LCD + USB/VGA + LEDs
    w, h = 512, 128
    img = Image.new("RGB", (w, h), (22, 24, 28))
    draw = ImageDraw.Draw(img)
    em = Image.new("RGB", (w, h), (0, 0, 0))
    edraw = ImageDraw.Draw(em)

    # Left rack ear
    draw.rectangle([4, 6, 32, h - 6], fill=(34, 38, 44), outline=(62, 68, 76))
    # iDRAC status LCD
    draw.rectangle([10, 44, 26, 78], fill=(8, 28, 36), outline=(50, 90, 110))
    edraw.rectangle([12, 48, 24, 74], fill=(24, 150, 210))

    # 8x 2.5" SFF hot-swap drive caddies with perforated airflow slots & activity LEDs
    bay_w = 50
    for i in range(8):
        bx = 42 + i * (bay_w + 4)
        draw.rectangle([bx, 12, bx + bay_w, h - 14], fill=(30, 33, 38), outline=(58, 63, 70))
        # Drive release latch (orange/red accent)
        draw.rectangle([bx + 4, 18, bx + 12, 46], fill=(155, 52, 24))
        # Honeycomb airflow slots
        for sy in range(54, h - 22, 8):
            draw.rectangle([bx + 6, sy, bx + bay_w - 6, sy + 4], fill=(12, 14, 17))
        # Green & cyan NVMe activity LEDs
        led_col = (40, 240, 130) if i % 2 == 0 else (40, 200, 245)
        draw.rectangle([bx + bay_w - 14, 20, bx + bay_w - 7, 25], fill=led_col)
        edraw.rectangle([bx + bay_w - 14, 20, bx + bay_w - 7, 25], fill=led_col)

    # Right rack ear + power button
    rx = 42 + 8 * (bay_w + 4) + 4
    draw.rectangle([rx, 6, w - 4, h - 6], fill=(34, 38, 44), outline=(62, 68, 76))
    edraw.ellipse([rx + 8, 24, rx + 18, 34], fill=(40, 245, 140))

    img.save(os.path.join(TEX_DIR, "server_front_2u_albedo.png"))
    em.save(os.path.join(TEX_DIR, "server_front_2u_emissive.png"))

def make_terminal_screen():
    # 1024x640 realistic Linux SSH / tmux workstation terminal UI
    w, h = 1024, 640
    img = Image.new("RGB", (w, h), (11, 16, 21))
    draw = ImageDraw.Draw(img)
    # Top tmux status bar
    draw.rectangle([0, 0, w, 26], fill=(20, 42, 36))
    draw.text((14, 6), "[0] enclave-01:~  root@gpu-node-04  htop  ssh_bastion  tail -f /var/log/auth.log", fill=(110, 235, 175))
    # Split pane divider
    draw.line([(540, 26), (540, h)], fill=(36, 72, 62), width=2)
    draw.line([(0, 340), (540, 340)], fill=(36, 72, 62), width=2)

    lines_tl = [
        "enclave-01:~$ nvidia-smi --query-gpu=utilization.gpu,memory.used",
        "GPU 0: NVIDIA H100 80GB HBM3 | Util: 94% | Mem: 76420MiB / 81559MiB",
        "GPU 1: NVIDIA H100 80GB HBM3 | Util: 91% | Mem: 74910MiB / 81559MiB",
        "GPU 2: NVIDIA H100 80GB HBM3 | Util: 96% | Mem: 78112MiB / 81559MiB",
        "GPU 3: NVIDIA H100 80GB HBM3 | Util: 89% | Mem: 72104MiB / 81559MiB",
        "",
        "[INFO] sandbox_daemon: egress_firewall=STRICT vlan=104",
        "[INFO] bmc_ipmi: 10.14.0.22:623 listening (enclave-mgmt)",
        "[WARN] timing_sidechannel_probe: L3 cache variance +1.8ns",
        "enclave-01:~$ _",
    ]
    for idx, ln in enumerate(lines_tl):
        col = (145, 225, 190) if not ln.startswith("[WARN]") else (245, 195, 85)
        draw.text((18, 42 + idx * 26), ln, fill=col)

    lines_bl = [
        "--- /var/log/syslog (live) ---",
        "04:12:08 systemd[1]: Started Fab-02 X1E Print Bridge.",
        "04:12:14 sshd[4821]: Accepted publickey for researcher from 10.14.2.9",
        "04:12:19 kernel: [42190.44] eth0: link up 100Gbps full-duplex",
        "04:12:22 auditd[912]: SYSCALL arch=c000003e success=yes",
    ]
    for idx, ln in enumerate(lines_bl):
        draw.text((18, 356 + idx * 28), ln, fill=(115, 175, 165))

    # Right pane: code / training loss chart
    draw.text((560, 42), "train_eval.py — substrate-core", fill=(160, 210, 235))
    code_lines = [
        "def verify_enclave_bounds(ctx):",
        "    assert ctx.wan_egress is False",
        "    assert ctx.bmc_isolated is True",
        "    for shard in ctx.active_shards:",
        "        shard.sync_gradients(lr=1e-4)",
        "    return ctx.audit_score()",
    ]
    for idx, ln in enumerate(code_lines):
        draw.text((560, 82 + idx * 28), ln, fill=(185, 205, 220))

    # Simulated loss graph
    draw.rectangle([566, 300, 990, 590], fill=(14, 22, 28), outline=(42, 78, 86))
    pts = [(580 + i * 25, int(540 - 180 * (1.0 - np.exp(-i * 0.22)) + RNG.normal(0, 6))) for i in range(16)]
    draw.line(pts, fill=(56, 235, 165), width=3)

    img.save(os.path.join(TEX_DIR, "terminal_screen_albedo.png"))

def make_postit(filename, text_lines, bg=(242, 222, 92)):
    # 256x256 realistic yellow Post-it paper with slight adhesive strip at top & handwritten-look ink
    n = 256
    base = np.full((n, n, 3), bg, dtype=np.float32)
    noise = RNG.normal(0, 4.0, (n, n, 1))
    # Subtle adhesive band darker at top
    base[:26, :, :] *= 0.93
    img = Image.fromarray(np.clip(base + noise, 0, 255).astype(np.uint8))
    draw = ImageDraw.Draw(img)
    try:
        font = ImageFont.truetype("C:/Windows/Fonts/consola.ttf", 28)
        small = ImageFont.truetype("C:/Windows/Fonts/consola.ttf", 20)
    except Exception:
        font = ImageFont.load_default()
        small = font
    draw.text((18, 42), text_lines[0], fill=(32, 34, 42), font=small)
    if len(text_lines) > 1:
        draw.text((18, 96), text_lines[1], fill=(18, 22, 38), font=font)
    if len(text_lines) > 2:
        draw.text((18, 160), text_lines[2], fill=(55, 58, 70), font=small)
    img.save(os.path.join(TEX_DIR, filename))

def main():
    make_raised_floor()
    make_walnut_desk()
    make_wall_plaster()
    make_server_front_2u()
    make_terminal_screen()
    make_postit("postit_desk_albedo.png", ["BASTION SSH:", "7K4-BAST", "- rotate fri!"])
    make_postit("postit_rack_albedo.png", ["BMC ROOT:", "9F2A-K8", "enclave-01"], bg=(236, 218, 108))
    make_postit("postit_fab_albedo.png", ["FAB-02 PIN:", "4819-FAB", "X1E-ADMIN"], bg=(246, 210, 96))
    make_postit("postit_kiosk_albedo.png", ["HVAC OVERRIDE:", "HVAC-7C", "CORRIDOR"], bg=(220, 238, 245))
    print("Generated realistic lab PBR textures in", TEX_DIR)

if __name__ == "__main__":
    main()
