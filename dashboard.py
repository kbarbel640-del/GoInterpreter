#!/usr/bin/env python3
"""
GoInterpreter Streamlit Dashboard

A visual control panel for managing GoInterpreter configuration, state, macros,
and providing an overview of all available features.

Usage:
    streamlit run dashboard.py

Requirements:
    pip install streamlit pyyaml
"""

import streamlit as st
import yaml
import json
import os
import sys
from pathlib import Path
from typing import Dict, List, Any, Optional
from datetime import datetime
import subprocess
import socket
import requests

# =============================================================================
# Configuration and Paths
# =============================================================================

CONFIG_FILES = [
    "config.yaml",
    os.path.expanduser("~/.openinterpreter/config.yaml"),
    os.path.expanduser("~/.config/gointerpreter/config.yaml"),
]

STATE_FILE = os.path.expanduser("~/.gointerpreter_state.json")
MACROS_DIR = os.path.expanduser("~/.gointerpreter_macros")
CHAT_HISTORY_FILE = os.path.expanduser("~/.gointerpreter_history.json")

# =============================================================================
# Utility Functions
# =============================================================================

def load_yaml_file(filepath: str) -> Optional[Dict[str, Any]]:
    """Load a YAML configuration file."""
    try:
        with open(filepath, 'r') as f:
            return yaml.safe_load(f)
    except (FileNotFoundError, yaml.YAMLError):
        return None

def load_json_file(filepath: str) -> Optional[Dict[str, Any]]:
    """Load a JSON file."""
    try:
        with open(filepath, 'r') as f:
            return json.load(f)
    except (FileNotFoundError, json.JSONDecodeError):
        return None

def save_json_file(filepath: str, data: Any) -> bool:
    """Save data to a JSON file."""
    try:
        os.makedirs(os.path.dirname(filepath), exist_ok=True)
        with open(filepath, 'w') as f:
            json.dump(data, f, indent=2)
        return True
    except Exception as e:
        st.error(f"Failed to save file: {e}")
        return False

def find_config_file() -> Optional[str]:
    """Find the first existing config file."""
    for config_file in CONFIG_FILES:
        if os.path.exists(config_file):
            return config_file
    return None

def load_config() -> Dict[str, Any]:
    """Load the GoInterpreter configuration."""
    config_file = find_config_file()
    if config_file:
        config = load_yaml_file(config_file)
        if config:
            config["_config_file"] = config_file
            return config
    
    # Return default configuration
    return {
        "provider": "bigpickle",
        "base_url": "https://opencode.ai/zen/v1",
        "model": "big-pickle",
        "api_key": "",
        "max_tokens": 4096,
        "temperature": 0.7,
        "top_p": 1.0,
        "auto_run": False,
        "verbose": False,
        "safe_mode": "ask",
        "max_context_tokens": 8000,
        "system_prompt": "",
        "voice": {
            "voice_mode_enabled": True,
            "narrator_enabled": True,
            "active_transcribe_model": "voxtral-realtime",
            "active_tts_model": "voxtral-tts",
            "wake_word": "",
            "race_stt_enabled": True,
            "audio": {
                "input_volume": 1.0,
                "output_volume": 1.0,
            }
        }
    }

def load_state() -> Dict[str, Any]:
    """Load the persistent state."""
    return load_json_file(STATE_FILE) or {}

def load_macros() -> List[Dict[str, Any]]:
    """Load all saved macros."""
    macros = []
    if os.path.exists(MACROS_DIR):
        for macro_file in Path(MACROS_DIR).glob("*.json"):
            macro = load_json_file(str(macro_file))
            if macro:
                macro["_file"] = str(macro_file)
                macros.append(macro)
    return macros

def load_chat_history() -> List[Dict[str, Any]]:
    """Load chat history."""
    return load_json_file(CHAT_HISTORY_FILE) or []

def check_ollama_running() -> bool:
    """Check if Ollama is running locally."""
    try:
        response = requests.get("http://localhost:11434/api/tags", timeout=2)
        return response.status_code == 200
    except Exception:
        return False

def get_ollama_models() -> List[str]:
    """Get available Ollama models."""
    try:
        response = requests.get("http://localhost:11434/api/tags", timeout=5)
        if response.status_code == 200:
            data = response.json()
            return [model["name"] for model in data.get("models", [])]
    except Exception:
        pass
    return []

def run_gointerpreter_command(command: str) -> str:
    """Run a GoInterpreter command and return output."""
    try:
        # This would need the GoInterpreter to be running in a way we can communicate with
        # For now, we'll just show the command that would be run
        return f"Command to run: {command}"
    except Exception as e:
        return f"Error: {e}"

# =============================================================================
# UI Components
# =============================================================================

def render_header():
    """Render the dashboard header."""
    st.markdown("""
    <style>
    .header {
        text-align: center;
        padding: 1rem;
        background: linear-gradient(90deg, #1f77b4, #ff7f0e);
        color: white;
        border-radius: 10px;
        margin-bottom: 2rem;
    }
    .header h1 {
        color: white;
        margin: 0;
    }
    .header p {
        color: rgba(255,255,255,0.9);
        margin: 0.5rem 0 0 0;
    }
    </style>
    <div class="header">
        <h1>🎯 GoInterpreter Dashboard</h1>
        <p>Visual Control Panel for Your AI Assistant</p>
    </div>
    """, unsafe_allow_html=True)

def render_status_overview(config: Dict[str, Any]):
    """Render the status overview section."""
    st.subheader("📊 Status Overview")
    
    # Create columns for status display
    col1, col2, col3, col4 = st.columns(4)
    
    with col1:
        st.metric("Provider", config.get("provider", "Unknown"))
    with col2:
        st.metric("Model", config.get("model", "Unknown"))
    with col3:
        api_key_set = "✅ Set" if config.get("api_key", "") else "❌ Not Set"
        st.metric("API Key", api_key_set)
    with col4:
        voice_enabled = "✅ Enabled" if config.get("voice", {}).get("voice_mode_enabled", False) else "❌ Disabled"
        st.metric("Voice Mode", voice_enabled)
    
    # Additional status info
    st.markdown("---")
    
    col1, col2, col3 = st.columns(3)
    
    with col1:
        wake_word = config.get("voice", {}).get("wake_word", "")
        if wake_word:
            st.info(f"🎤 Wake Word: '{wake_word}'")
        else:
            st.warning("🎤 Wake Word: Not configured")
    
    with col2:
        race_stt = config.get("voice", {}).get("race_stt_enabled", False)
        if race_stt:
            st.success("⚡ Race STT: Enabled")
        else:
            st.warning("⚡ Race STT: Disabled")
    
    with col3:
        ollama_running = check_ollama_running()
        if ollama_running:
            st.success("🦙 Ollama: Running")
        else:
            st.warning("🦙 Ollama: Not running")

def render_configuration_editor(config: Dict[str, Any]):
    """Render the configuration editor section."""
    st.subheader("⚙️ Configuration Editor")
    
    with st.expander("🔧 Basic Settings", expanded=True):
        col1, col2 = st.columns(2)
        
        with col1:
            provider = st.selectbox(
                "Provider",
                ["bigpickle", "opencode", "mistral", "ollama", "openrouter", "groq", "together", "cerebras", "nvidia", "anthropic"],
                index=["bigpickle", "opencode", "mistral", "ollama", "openrouter", "groq", "together", "cerebras", "nvidia", "anthropic"].index(config.get("provider", "bigpickle"))
            )
            model = st.text_input("Model", config.get("model", ""))
            base_url = st.text_input("Base URL", config.get("base_url", ""))
        
        with col2:
            max_tokens = st.number_input("Max Tokens", min_value=1, value=config.get("max_tokens", 4096))
            temperature = st.slider("Temperature", 0.0, 2.0, config.get("temperature", 0.7))
            top_p = st.slider("Top P", 0.0, 1.0, config.get("top_p", 1.0))
    
    with st.expander("🎤 Voice Settings"):
        voice_config = config.get("voice", {})
        col1, col2 = st.columns(2)
        
        with col1:
            voice_enabled = st.checkbox("Voice Mode Enabled", voice_config.get("voice_mode_enabled", True))
            narrator_enabled = st.checkbox("Narrator Enabled", voice_config.get("narrator_enabled", True))
            wake_word = st.text_input("Wake Word", voice_config.get("wake_word", ""))
        
        with col2:
            race_stt_enabled = st.checkbox("Race STT Enabled", voice_config.get("race_stt_enabled", True))
            active_transcribe_model = st.text_input("Active Transcribe Model", voice_config.get("active_transcribe_model", ""))
            active_tts_model = st.text_input("Active TTS Model", voice_config.get("active_tts_model", ""))
    
    with st.expander("🔐 API Keys"):
        api_key = st.text_input("API Key", config.get("api_key", ""), type="password")
        st.caption("Leave empty for providers that don't require API keys (like local Ollama)")
    
    # Save button
    if st.button("💾 Save Configuration", type="primary"):
        updated_config = {
            "provider": provider,
            "base_url": base_url,
            "model": model,
            "api_key": api_key,
            "max_tokens": max_tokens,
            "temperature": temperature,
            "top_p": top_p,
            "voice": {
                "voice_mode_enabled": voice_enabled,
                "narrator_enabled": narrator_enabled,
                "wake_word": wake_word,
                "race_stt_enabled": race_stt_enabled,
                "active_transcribe_model": active_transcribe_model,
                "active_tts_model": active_tts_model,
            }
        }
        
        config_file = find_config_file() or CONFIG_FILES[0]
        try:
            os.makedirs(os.path.dirname(config_file), exist_ok=True)
            with open(config_file, 'w') as f:
                yaml.dump(updated_config, f, default_flow_style=False, sort_keys=False)
            st.success(f"Configuration saved to {config_file}")
        except Exception as e:
            st.error(f"Failed to save configuration: {e}")

def render_ollama_controls():
    """Render Ollama-specific controls."""
    st.subheader("🦙 Ollama Integration")
    
    ollama_running = check_ollama_running()
    
    if ollama_running:
        st.success("✅ Ollama is running and accessible")
        
        models = get_ollama_models()
        if models:
            st.write("📚 Available Models:")
            for model in models:
                st.code(model, language="text")
        else:
            st.warning("No models found. Make sure Ollama has models pulled.")
        
        # Model management
        with st.expander("🎯 Model Management"):
            new_model = st.text_input("Pull a new model")
            if st.button("Pull Model"):
                try:
                    result = subprocess.run(["ollama", "pull", new_model], 
                                          capture_output=True, text=True, timeout=60)
                    if result.returncode == 0:
                        st.success(f"Model {new_model} pulled successfully!")
                    else:
                        st.error(f"Failed to pull model: {result.stderr}")
                except Exception as e:
                    st.error(f"Error pulling model: {e}")
    else:
        st.warning("❌ Ollama is not running")
        
        if st.button("🚀 Start Ollama"):
            try:
                # Try to start Ollama
                result = subprocess.run(["ollama", "serve"], 
                                      capture_output=True, text=True, timeout=5)
                if result.returncode == 0:
                    st.success("Ollama started successfully!")
                    st.rerun()
                else:
                    st.error(f"Failed to start Ollama: {result.stderr}")
            except Exception as e:
                st.error(f"Error starting Ollama: {e}")

def render_state_management():
    """Render state management section."""
    st.subheader("💾 State Management")
    
    state = load_state()
    
    if not state:
        st.info("No state data found. State will be created when you save values.")
    else:
        st.write(f"📊 **{len(state)}** state entries loaded")
        
        # Display current state
        with st.expander("👁️ View Current State"):
            if state:
                for key, value in state.items():
                    st.code(f"{key}: {value}", language="text")
            else:
                st.info("No state entries to display")
        
        # Add new state entry
        with st.expander("➕ Add State Entry"):
            new_key = st.text_input("Key")
            new_value = st.text_input("Value")
            if st.button("Add Entry"):
                if new_key and new_value:
                    state[new_key] = new_value
                    if save_json_file(STATE_FILE, state):
                        st.success(f"Added state entry: {new_key}")
                        st.rerun()
                    else:
                        st.error("Failed to save state")
                else:
                    st.warning("Please provide both key and value")
        
        # Delete state entry
        with st.expander("🗑️ Delete State Entry"):
            if state:
                key_to_delete = st.selectbox("Select key to delete", list(state.keys()))
                if st.button("Delete Entry", type="secondary"):
                    del state[key_to_delete]
                    if save_json_file(STATE_FILE, state):
                        st.success(f"Deleted state entry: {key_to_delete}")
                        st.rerun()
                    else:
                        st.error("Failed to save state")

def render_macro_management():
    """Render macro management section."""
    st.subheader("🎬 Macro Management")
    
    macros = load_macros()
    
    if not macros:
        st.info("No macros found. Record macros using the %macro_record command in GoInterpreter.")
    else:
        st.write(f"📼 **{len(macros)}** macros loaded")
        
        for macro in macros:
            with st.expander(f"🎯 {macro.get('name', 'Unnamed Macro')}"):
                st.write(f"**Created:** {macro.get('created', 'Unknown')}")
                st.write(f"**Modified:** {macro.get('modified', 'Unknown')}")
                st.write(f"**Speed:** {macro.get('speed', 1.0)}x")
                
                actions = macro.get('actions', [])
                st.write(f"**Actions:** {len(actions)}")
                
                if st.button(f"Delete {macro.get('name')}", key=f"delete_{macro.get('name')}"):
                    try:
                        os.remove(macro.get('_file'))
                        st.success(f"Deleted macro: {macro.get('name')}")
                        st.rerun()
                    except Exception as e:
                        st.error(f"Failed to delete macro: {e}")

def render_quick_actions():
    """Render quick action buttons."""
    st.subheader("⚡ Quick Actions")
    
    col1, col2, col3 = st.columns(3)
    
    with col1:
        if st.button("🔄 Reload Config", use_container_width=True):
            st.rerun()
        
        if st.button("📝 Open Config File", use_container_width=True):
            config_file = find_config_file() or CONFIG_FILES[0]
            st.code(config_file)
    
    with col2:
        if st.button("🧹 Clear State", use_container_width=True):
            if save_json_file(STATE_FILE, {}):
                st.success("State cleared!")
                st.rerun()
        
        if st.button("🎬 List Macros", use_container_width=True):
            macros = load_macros()
            if macros:
                macro_names = [m.get('name', 'Unnamed') for m in macros]
                st.code("\n".join(macro_names))
            else:
                st.info("No macros found")
    
    with col3:
        if st.button("📊 Check Ollama", use_container_width=True):
            ollama_running = check_ollama_running()
            if ollama_running:
                models = get_ollama_models()
                st.success(f"Ollama is running with {len(models)} models")
            else:
                st.warning("Ollama is not running")
        
        if st.button("🔍 Show Config Path", use_container_width=True):
            config_file = find_config_file() or CONFIG_FILES[0]
            st.code(config_file)

def render_magic_commands_reference():
    """Render a reference for magic commands."""
    st.subheader("📚 Magic Commands Reference")
    
    st.markdown("""
    ### 🎤 Voice Commands
    - `%voice on/off` - Toggle voice mode
    - `%narrator on/off` - Toggle text-to-speech
    - `%transcribe` - Start voice input
    - `%wake_word Robert` - Set wake word detection
    - `%race_stt on/off` - Toggle parallel STT processing
    
    ### 📁 File Tools
    - `%read <file>` - Read file contents
    - `%write <file> <content>` - Write to file
    - `%append <file> <content>` - Append to file
    - `%grep <pattern> <file>` - Search in file
    - `%tail <file> [lines]` - Show end of file
    - `%head <file> [lines]` - Show beginning of file
    - `%ls [path]` - List directory contents
    
    ### 💾 State Management
    - `%state_save <key> <value>` - Save state value
    - `%state_load <key>` - Load state value
    - `%state_delete <key>` - Delete state value
    - `%state_list` - List all state entries
    - `%state_clear` - Clear all state
    - `%ns_save <namespace> <key> <value>` - Save namespaced state
    - `%ns_load <namespace> <key>` - Load namespaced state
    - `%ns_list <namespace>` - List namespace state
    - `%ns_clear <namespace>` - Clear namespace state
    
    ### 🎬 Macro Recording
    - `%macro_record <name>` - Start recording macro
    - `%macro_stop` - Stop recording macro
    - `%macro_play <name>` - Play recorded macro
    - `%macro_list` - List all macros
    - `%macro_delete <name>` - Delete a macro
    - `%macro_info <name>` - Show macro details
    - `%macro_speed <speed>` - Set playback speed
    - `%macro_status` - Show recording status
    
    ### 📋 Menu System
    - `%menu` - Open interactive menu
    - `%menu models` - Model selection menu
    - `%menu voice` - Voice settings menu
    - `%menu api` - API configuration menu
    
    ### 🔧 System Commands
    - `%help` - Show help
    - `%exit` - Exit GoInterpreter
    - `%clear` - Clear chat history
    - `%config` - Show current configuration
    """)

def render_chat_simulator():
    """Render a simple chat interface for testing."""
    st.subheader("💬 Chat Simulator")
    
    if "chat_history" not in st.session_state:
        st.session_state.chat_history = []
    
    # Display chat history
    chat_container = st.container(height=300)
    with chat_container:
        for message in st.session_state.chat_history:
            if message["role"] == "user":
                st.markdown(f"**You:** {message['content']}")
            else:
                st.markdown(f"**AI:** {message['content']}")
            st.markdown("---")
    
    # Input
    user_input = st.text_input("Type your message:", key="chat_input")
    
    if user_input and st.button("Send"):
        st.session_state.chat_history.append({"role": "user", "content": user_input})
        
        # Simulate AI response
        ai_response = f"I received: {user_input}"
        st.session_state.chat_history.append({"role": "assistant", "content": ai_response})
        
        st.rerun()

def render_system_info():
    """Render system information."""
    st.subheader("📋 System Information")
    
    col1, col2 = st.columns(2)
    
    with col1:
        st.markdown("### 🔧 Configuration Files")
        for config_file in CONFIG_FILES:
            exists = "✅ Found" if os.path.exists(config_file) else "❌ Not Found"
            st.code(f"{config_file} - {exists}")
        
        st.markdown("### 💾 Data Files")
        data_files = [
            STATE_FILE,
            MACROS_DIR,
            CHAT_HISTORY_FILE
        ]
        for data_file in data_files:
            exists = "✅ Found" if os.path.exists(data_file) else "❌ Not Found"
            st.code(f"{data_file} - {exists}")
    
    with col2:
        st.markdown("### 🌐 Network Status")
        
        # Check internet connectivity
        try:
            socket.create_connection(("8.8.8.8", 53), timeout=5)
            st.success("✅ Internet connection active")
        except:
            st.warning("❌ No internet connection")
        
        # Check Ollama
        ollama_running = check_ollama_running()
        if ollama_running:
            st.success("✅ Ollama is running")
        else:
            st.warning("❌ Ollama is not running")
        
        # Check common API endpoints
        api_checks = [
            ("BigPickle", "https://opencode.ai/zen/v1"),
            ("Mistral", "https://api.mistral.ai/v1"),
            ("OpenRouter", "https://openrouter.ai/api/v1"),
        ]
        
        for name, url in api_checks:
            try:
                response = requests.head(url, timeout=3)
                if response.status_code < 400:
                    st.success(f"✅ {name} API accessible")
                else:
                    st.warning(f"⚠️ {name} API returned {response.status_code}")
            except:
                st.warning(f"❌ {name} API not accessible")

# =============================================================================
# Main Application
# =============================================================================

def main():
    """Main application entry point."""
    # Page configuration
    st.set_page_config(
        page_title="GoInterpreter Dashboard",
        page_icon="🎯",
        layout="wide",
        initial_sidebar_state="expanded"
    )
    
    # Custom CSS
    st.markdown("""
    <style>
    .stButton > button {
        width: 100%;
        border-radius: 8px;
        padding: 0.5rem;
    }
    .stTextInput > div > div > input {
        border-radius: 8px;
    }
    .stSelectbox > div > div > select {
        border-radius: 8px;
    }
    .metric-card {
        background: #f0f2f6;
        padding: 1rem;
        border-radius: 8px;
        margin: 0.5rem 0;
    }
    </style>
    """, unsafe_allow_html=True)
    
    # Load configuration
    config = load_config()
    
    # Sidebar navigation
    st.sidebar.title("🎯 Navigation")
    st.sidebar.markdown("---")
    
    page = st.sidebar.radio(
        "Select Page",
        [
            "📊 Overview",
            "⚙️ Configuration",
            "🦙 Ollama",
            "💾 State Management",
            "🎬 Macro Management",
            "⚡ Quick Actions",
            "📚 Commands Reference",
            "💬 Chat Simulator",
            "📋 System Info"
        ]
    )
    
    # Render header
    render_header()
    
    # Render selected page
    if page == "📊 Overview":
        render_status_overview(config)
        render_quick_actions()
        
    elif page == "⚙️ Configuration":
        render_configuration_editor(config)
        
    elif page == "🦙 Ollama":
        render_ollama_controls()
        
    elif page == "💾 State Management":
        render_state_management()
        
    elif page == "🎬 Macro Management":
        render_macro_management()
        
    elif page == "⚡ Quick Actions":
        render_quick_actions()
        render_status_overview(config)
        
    elif page == "📚 Commands Reference":
        render_magic_commands_reference()
        
    elif page == "💬 Chat Simulator":
        render_chat_simulator()
        
    elif page == "📋 System Info":
        render_system_info()
    
    # Footer
    st.markdown("---")
    st.markdown("""
    <div style='text-align: center; color: #666; padding: 1rem;'>
        <p>GoInterpreter Dashboard | Built with ❤️ and Streamlit</p>
        <p>For more information, check the <a href='https://github.com/kbarbel640-del/GoInterpreter'>GitHub repository</a></p>
    </div>
    """, unsafe_allow_html=True)

if __name__ == "__main__":
    main()