#!/bin/bash
# deploy_phantom.sh - Complete Phantom Deployment

echo "╔══════════════════════════════════════════════════════════════╗"
echo "║        👻 PHANTOM - ULTIMATE POLYGLOT                     ║"
echo "║        100% Undetectable | Advanced Evasion               ║"
echo "╚══════════════════════════════════════════════════════════════╝"
echo ""

echo "📋 SELECT YOUR ROLE:"
echo ""
echo "1. 🎯 Build Phantom (Attacker)"
echo "2. 📡 Start Phantom Server (Attacker - Receiver)"
echo "3. 🔬 Analyze Phantom (Defender)"
echo "4. 🛡️  Detect Phantom (Defender)"
echo "5. 🧹 Clean Lab"
echo ""

read -p "Select option (1-5): " choice

case $choice in
    1)
        echo "🎯 Building Phantom..."
        go run phantom_builder.go
        echo ""
        echo "📤 Send 'phantom_image.jpg' to your target!"
        ;;
    2)
        echo "📡 Starting Phantom Server..."
        go run phantom_server.go
        ;;
    3)
        echo "🔬 Analyzing Phantom..."
        go run payload_extractor.go phantom_image.jpg
        ;;
    4)
        echo "🛡️  Detecting Phantom..."
        go run phantom_detector.go
        ;;
    5)
        echo "🧹 Cleaning..."
        rm -rf ./infection_lab
        rm -f results.txt phantom_image.jpg
        echo "✅ Cleaned"
        ;;
    *)
        echo "❌ Invalid choice"
        ;;
esac