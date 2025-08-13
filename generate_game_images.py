#!/usr/bin/env python3
"""
Generate casino game images for the games in our database
"""

from PIL import Image, ImageDraw, ImageFont, ImageFilter
import json
import os
import random
import colorsys

def generate_gradient_background(size, theme):
    """Generate a gradient background based on theme"""
    img = Image.new('RGB', size)
    draw = ImageDraw.Draw(img)
    
    # Theme-based color schemes
    color_schemes = {
        'egyptian': [(212, 175, 55), (139, 69, 19)],  # Gold to brown
        'fruit': [(255, 69, 0), (255, 140, 0)],        # Red-orange to orange
        'asian': [(220, 20, 60), (255, 215, 0)],       # Crimson to gold
        'fantasy': [(138, 43, 226), (75, 0, 130)],     # Blue-violet to indigo
        'mythology': [(70, 130, 180), (25, 25, 112)],  # Steel blue to midnight
        'space': [(25, 25, 112), (138, 43, 226)],      # Midnight to violet
        'adventure': [(34, 139, 34), (0, 100, 0)],     # Forest to dark green
        'animals': [(255, 140, 0), (139, 69, 19)],     # Orange to brown
        'pirate': [(0, 0, 128), (0, 191, 255)],        # Navy to deep sky
        'western': [(139, 69, 19), (255, 140, 0)],     # Brown to orange
        'default': [(75, 0, 130), (255, 0, 255)]       # Indigo to magenta
    }
    
    # Get colors for theme
    theme_key = theme[0] if theme else 'default'
    colors = color_schemes.get(theme_key, color_schemes['default'])
    
    # Create gradient
    for y in range(size[1]):
        ratio = y / size[1]
        r = int(colors[0][0] * (1 - ratio) + colors[1][0] * ratio)
        g = int(colors[0][1] * (1 - ratio) + colors[1][1] * ratio)
        b = int(colors[0][2] * (1 - ratio) + colors[1][2] * ratio)
        draw.rectangle([(0, y), (size[0], y + 1)], fill=(r, g, b))
    
    return img

def draw_slot_reels(draw, center_x, center_y, size):
    """Draw stylized slot machine reels"""
    reel_width = size // 3
    reel_height = size
    
    # Draw three reels
    for i in range(3):
        x = center_x - reel_width * 1.5 + i * reel_width
        # Reel background
        draw.rounded_rectangle(
            [(x, center_y - reel_height//2), (x + reel_width - 5, center_y + reel_height//2)],
            radius=10,
            fill=(255, 255, 255, 200)
        )
        
        # Draw symbols
        symbols = ['7', '♠', '♥', '♦', '♣', '🍒', '🍋', '🔔', '💎', '⭐']
        symbol = random.choice(symbols)
        
        # Try to draw text symbol
        try:
            font_size = reel_width // 2
            draw.text((x + reel_width//2 - 10, center_y - font_size//2), 
                     symbol, fill=(50, 50, 50), anchor='mm')
        except:
            # Fallback to simple shapes if font doesn't support symbols
            draw.ellipse(
                [(x + 10, center_y - 20), (x + reel_width - 15, center_y + 20)],
                fill=(255, 215, 0)
            )

def draw_cards(draw, center_x, center_y, size):
    """Draw playing cards"""
    card_width = size // 4
    card_height = int(card_width * 1.4)
    
    # Draw two overlapping cards
    for i, offset in enumerate([-20, 20]):
        x = center_x + offset - card_width // 2
        y = center_y - card_height // 2 + i * 10
        
        # Card background
        draw.rounded_rectangle(
            [(x, y), (x + card_width, y + card_height)],
            radius=5,
            fill=(255, 255, 255),
            outline=(0, 0, 0),
            width=2
        )
        
        # Card suit
        suits = ['♠', '♥', '♦', '♣']
        suit = suits[i % 4]
        color = (255, 0, 0) if suit in ['♥', '♦'] else (0, 0, 0)
        
        # Draw suit symbol (simplified)
        if suit in ['♥', '♦']:
            draw.polygon(
                [(x + card_width//2, y + 20),
                 (x + card_width//2 - 10, y + 30),
                 (x + card_width//2, y + 40),
                 (x + card_width//2 + 10, y + 30)],
                fill=color
            )
        else:
            draw.ellipse(
                [(x + card_width//2 - 10, y + 20),
                 (x + card_width//2 + 10, y + 40)],
                fill=color
            )

def draw_roulette(draw, center_x, center_y, size):
    """Draw a roulette wheel"""
    radius = size // 2
    
    # Outer circle
    draw.ellipse(
        [(center_x - radius, center_y - radius),
         (center_x + radius, center_y + radius)],
        fill=(139, 69, 19),
        outline=(255, 215, 0),
        width=5
    )
    
    # Inner sections
    sections = 12
    for i in range(sections):
        angle = i * 360 / sections
        color = (255, 0, 0) if i % 2 == 0 else (0, 0, 0)
        start_angle = angle - 180 / sections
        end_angle = angle + 180 / sections
        
        draw.pieslice(
            [(center_x - radius + 10, center_y - radius + 10),
             (center_x + radius - 10, center_y + radius - 10)],
            start=start_angle,
            end=end_angle,
            fill=color
        )
    
    # Center circle
    draw.ellipse(
        [(center_x - 20, center_y - 20),
         (center_x + 20, center_y + 20)],
        fill=(255, 215, 0)
    )

def create_game_image(game_data, size=(400, 300)):
    """Create a game image based on game data"""
    # Create base image with gradient
    img = generate_gradient_background(size, game_data.get('theme_tags', []))
    draw = ImageDraw.Draw(img, 'RGBA')
    
    center_x = size[0] // 2
    center_y = size[1] // 2
    
    # Draw game-specific elements based on mechanics
    mechanics = game_data.get('mechanics', [])
    if 'slots' in mechanics:
        draw_slot_reels(draw, center_x, center_y - 20, min(size[0], size[1]) // 2)
    elif 'roulette' in mechanics:
        draw_roulette(draw, center_x, center_y - 20, min(size[0], size[1]) // 2)
    elif 'cards' in mechanics or 'table' in mechanics:
        draw_cards(draw, center_x, center_y - 20, min(size[0], size[1]) // 2)
    else:
        # Default: draw slot reels for slot games
        draw_slot_reels(draw, center_x, center_y - 20, min(size[0], size[1]) // 2)
    
    # Add overlay gradient for depth
    overlay = Image.new('RGBA', size, (0, 0, 0, 0))
    overlay_draw = ImageDraw.Draw(overlay)
    for y in range(size[1] // 3):
        alpha = int(100 * (1 - y / (size[1] / 3)))
        overlay_draw.rectangle([(0, y), (size[0], y + 1)], fill=(0, 0, 0, alpha))
    
    img = Image.alpha_composite(img.convert('RGBA'), overlay)
    
    # Add title banner
    banner_height = 60
    banner = Image.new('RGBA', (size[0], banner_height), (0, 0, 0, 180))
    banner_draw = ImageDraw.Draw(banner)
    
    # Title text
    title = game_data.get('title', 'Casino Game')
    try:
        # Try to use a better font if available
        font = ImageFont.truetype("/System/Library/Fonts/Helvetica.ttc", 24)
    except:
        font = ImageFont.load_default()
    
    # Draw title
    text_bbox = banner_draw.textbbox((0, 0), title, font=font)
    text_width = text_bbox[2] - text_bbox[0]
    text_x = (size[0] - text_width) // 2
    banner_draw.text((text_x, 20), title, fill=(255, 255, 255), font=font)
    
    # Provider text
    provider = game_data.get('provider', '')
    if provider:
        try:
            small_font = ImageFont.truetype("/System/Library/Fonts/Helvetica.ttc", 14)
        except:
            small_font = ImageFont.load_default()
        
        prov_bbox = banner_draw.textbbox((0, 0), provider, font=small_font)
        prov_width = prov_bbox[2] - prov_bbox[0]
        prov_x = (size[0] - prov_width) // 2
        banner_draw.text((prov_x, 40), provider, fill=(200, 200, 200), font=small_font)
    
    # Composite banner at bottom
    img.paste(banner, (0, size[1] - banner_height), banner)
    
    # Add slight blur for professional look
    img = img.filter(ImageFilter.SMOOTH_MORE)
    
    return img

# Load games data
with open('etl/seed_games.json', 'r') as f:
    games = json.load(f)

# Generate images for each game
for game in games:
    game_id = game['game_id']
    filename = f"{game_id}.jpg"
    filepath = os.path.join('frontend/web/assets/games', filename)
    
    # Generate image
    img = create_game_image(game)
    
    # Convert to RGB for JPEG
    if img.mode == 'RGBA':
        rgb_img = Image.new('RGB', img.size, (255, 255, 255))
        rgb_img.paste(img, mask=img.split()[3])
        img = rgb_img
    
    # Save image
    img.save(filepath, 'JPEG', quality=85, optimize=True)
    print(f"Generated {filename}")

print(f"\nGenerated {len(games)} game images successfully!")
