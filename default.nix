{ lib, buildGoModule, fetchFromGitHub }:

buildGoModule rec {
  pname = "claude-quota-client";
  version = "0.1.0";

  src = fetchFromGitHub {
    owner = "sh-sunfaded";
    repo = "claude-quota-client";
    rev = "v${version}";
    hash = "sha256-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=";
  };

  vendorHash = null; # No external Go dependencies

  subPackages = [
    "cmd/monitor"
    "cmd/toggle"
  ];

  # Rename binaries to match ironbar expectations
  postInstall = ''
    mv $out/bin/monitor $out/bin/claude-quota-monitor
    mv $out/bin/toggle $out/bin/claude-quota-toggle
  '';

  meta = with lib; {
    description = "Claude quota monitor and toggle for ironbar";
    homepage = "https://github.com/sh-sunfaded/claude-quota-client";
    license = licenses.asl20;
    mainProgram = "claude-quota-monitor";
    platforms = platforms.linux;
  };
}
