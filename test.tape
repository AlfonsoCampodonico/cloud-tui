Output "/tmp/cloud-tui-nav.gif"

Set Shell "bash"
Set Width 1200
Set Height 800
Set FontSize 14

Type "go run ."
Enter
Sleep 5s
Screenshot "/tmp/cloud-tui-n1-dashboard.png"

# Enter environments
Enter
Sleep 3s
Screenshot "/tmp/cloud-tui-n2-environments.png"

# Back to dashboard
Escape
Sleep 2s
Screenshot "/tmp/cloud-tui-n3-back-dashboard.png"

# Databases
Type "b"
Sleep 3s
Screenshot "/tmp/cloud-tui-n4-databases.png"

# Back to dashboard
Escape
Sleep 2s
Screenshot "/tmp/cloud-tui-n5-back-dashboard2.png"

# Caches
Type "C"
Sleep 3s
Screenshot "/tmp/cloud-tui-n6-caches.png"
