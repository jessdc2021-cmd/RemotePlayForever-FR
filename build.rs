//! Embeds the application icon and version information into the Windows executable.

fn main() {
    println!("cargo:rerun-if-changed=assets/icon.ico");
    println!("cargo:rerun-if-changed=Cargo.toml");

    let release = std::env::var("PROFILE").is_ok_and(|profile| profile == "release");

    #[cfg(windows)]
    {
        let mut res = winresource::WindowsResource::new();
        res.set_icon("assets/icon.ico");
        res.set("ProductName", "RemotePlayForever");
        res.set("FileDescription", "Steam Remote Play Together for any game");
        res.set("LegalCopyright", "MIT License");
        // Only shipped release executables request elevation. Debug builds and test harnesses
        // remain usable without a UAC prompt. Never attempt to bypass Windows UAC.
        if release {
            res.set_manifest(
                r#"<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3">
    <security>
      <requestedPrivileges>
        <requestedExecutionLevel level="requireAdministrator" uiAccess="false" />
      </requestedPrivileges>
    </security>
  </trustInfo>
</assembly>"#,
            );
        }
        if let Err(e) = res.compile() {
            if release {
                panic!("could not embed Windows resources and the release elevation manifest: {e}");
            }
            println!("cargo:warning=could not embed the Windows resources: {e}");
        }
    }
}
