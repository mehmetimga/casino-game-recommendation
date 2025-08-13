import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../../../data/models/game.dart';
import '../../../state/providers.dart';
import '../../../utils/rg.dart';

class GameCard extends ConsumerWidget {
  final Game game;

  const GameCard({
    super.key,
    required this.game,
  });

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final theme = Theme.of(context);
    final api = ref.read(apiClientProvider);
    
    return SizedBox(
      width: 180,
      child: Card(
        clipBehavior: Clip.antiAlias,
        elevation: 4,
        child: InkWell(
          onTap: () {
            // Send open event
            api.sendEvent(
              gameId: game.id,
              eventType: 'open',
            );
            
            // Navigate to game detail
            context.go('/game/${game.id}');
          },
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              // Game image
              AspectRatio(
                aspectRatio: 16 / 9,
                child: game.imageUrl != null
                    ? Image.network(
                        game.imageUrl!,
                        fit: BoxFit.cover,
                        errorBuilder: (context, error, stackTrace) {
                          return Container(
                            color: theme.colorScheme.surfaceVariant,
                            child: const Icon(
                              Icons.casino,
                              size: 48,
                            ),
                          );
                        },
                      )
                    : Container(
                        color: theme.colorScheme.surfaceVariant,
                        child: const Icon(
                          Icons.casino,
                          size: 48,
                        ),
                      ),
              ),
              
              // Game info
              Expanded(
                child: Padding(
                  padding: const EdgeInsets.all(12.0),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      // Title
                      Text(
                        game.title,
                        style: theme.textTheme.titleMedium?.copyWith(
                          fontWeight: FontWeight.bold,
                        ),
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                      ),
                      const SizedBox(height: 4),
                      
                      // Provider
                      Text(
                        game.provider,
                        style: theme.textTheme.bodySmall?.copyWith(
                          color: theme.colorScheme.onSurfaceVariant,
                        ),
                      ),
                      
                      const Spacer(),
                      
                      // Tags and info
                      Wrap(
                        spacing: 4,
                        runSpacing: 4,
                        children: [
                          // Volatility chip
                          if (game.volatility != null)
                            Chip(
                              label: Text(
                                game.volatility!,
                                style: const TextStyle(fontSize: 10),
                              ),
                              backgroundColor: RgUtils.getVolatilityColor(game.volatility),
                              visualDensity: VisualDensity.compact,
                              padding: EdgeInsets.zero,
                            ),
                          
                          // RTP chip
                          if (game.rtp != null)
                            Chip(
                              label: Text(
                                'RTP ${RgUtils.getRtpPercentage(game.rtp)}',
                                style: const TextStyle(fontSize: 10),
                              ),
                              visualDensity: VisualDensity.compact,
                              padding: EdgeInsets.zero,
                            ),
                          
                          // Feature tags (limit to 2)
                          ...game.featureTags.take(2).map((tag) => Chip(
                                label: Text(
                                  tag.replaceAll('_', ' '),
                                  style: const TextStyle(fontSize: 10),
                                ),
                                visualDensity: VisualDensity.compact,
                                padding: EdgeInsets.zero,
                              )),
                        ],
                      ),
                    ],
                  ),
                ),
              ),
              
              // Action buttons
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 8.0),
                child: Row(
                  mainAxisAlignment: MainAxisAlignment.spaceEvenly,
                  children: [
                    IconButton(
                      icon: const Icon(Icons.play_arrow),
                      onPressed: () {
                        // Send play event
                        api.sendEvent(
                          gameId: game.id,
                          eventType: 'spin',
                          value: 1,
                        );
                        
                        // In a real app, this would launch the game
                        ScaffoldMessenger.of(context).showSnackBar(
                          SnackBar(
                            content: Text('Playing ${game.title}'),
                            duration: const Duration(seconds: 2),
                          ),
                        );
                      },
                      tooltip: 'Play',
                    ),
                    IconButton(
                      icon: const Icon(Icons.thumb_up_outlined),
                      onPressed: () {
                        api.sendEvent(
                          gameId: game.id,
                          eventType: 'like',
                        );
                        
                        ScaffoldMessenger.of(context).showSnackBar(
                          const SnackBar(
                            content: Text('Added to liked games'),
                            duration: Duration(seconds: 1),
                          ),
                        );
                      },
                      tooltip: 'Like',
                    ),
                    IconButton(
                      icon: const Icon(Icons.thumb_down_outlined),
                      onPressed: () {
                        api.sendEvent(
                          gameId: game.id,
                          eventType: 'dislike',
                        );
                        
                        ScaffoldMessenger.of(context).showSnackBar(
                          const SnackBar(
                            content: Text('We\'ll show less games like this'),
                            duration: Duration(seconds: 1),
                          ),
                        );
                      },
                      tooltip: 'Not for me',
                    ),
                    IconButton(
                      icon: const Icon(Icons.favorite_border),
                      onPressed: () {
                        api.sendEvent(
                          gameId: game.id,
                          eventType: 'fav_add',
                        );
                        
                        ScaffoldMessenger.of(context).showSnackBar(
                          const SnackBar(
                            content: Text('Added to favorites'),
                            duration: Duration(seconds: 1),
                          ),
                        );
                      },
                      tooltip: 'Favorite',
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
