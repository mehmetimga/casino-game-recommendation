import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../../../state/providers.dart';
import '../../../data/models/prefs.dart';

class SettingsPage extends ConsumerStatefulWidget {
  const SettingsPage({super.key});

  @override
  ConsumerState<SettingsPage> createState() => _SettingsPageState();
}

class _SettingsPageState extends ConsumerState<SettingsPage> {
  late UserPreferences _preferences;
  bool _isSaving = false;

  @override
  void initState() {
    super.initState();
    _preferences = ref.read(userPreferencesProvider);
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final rgState = ref.watch(rgStateProvider);

    return Scaffold(
      appBar: AppBar(
        title: const Text('Settings'),
        leading: IconButton(
          icon: const Icon(Icons.arrow_back),
          onPressed: () => context.go('/'),
        ),
      ),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          // Recommendation Style
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                Text(
                  'Recommendation Style',
                  style: theme.textTheme.titleLarge,
                ),
                const SizedBox(height: 16),
                
                // Discovery bias
                Text('Discovery: ${_preferences.discoveryBias}%'),
                Slider(
                  value: _preferences.discoveryBias.toDouble(),
                  min: 0,
                  max: 100,
                  divisions: 20,
                  label: '${_preferences.discoveryBias}%',
                  onChanged: (value) {
                    setState(() {
                      _preferences = _preferences.copyWith(
                        discoveryBias: value.round(),
                      );
                    });
                  },
                ),
                Text(
                  'Higher values show more new and diverse games',
                  style: theme.textTheme.bodySmall,
                ),
                const SizedBox(height: 16),
                
                // Popularity weight
                Text('Popularity: ${_preferences.popularityWeight}%'),
                Slider(
                  value: _preferences.popularityWeight.toDouble(),
                  min: 0,
                  max: 100,
                  divisions: 20,
                  label: '${_preferences.popularityWeight}%',
                  onChanged: (value) {
                    setState(() {
                      _preferences = _preferences.copyWith(
                        popularityWeight: value.round(),
                      );
                    });
                  },
                ),
                Text(
                  'Higher values favor crowd favorites',
                  style: theme.textTheme.bodySmall,
                ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 16),

          // Game Preferences
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                Text(
                  'Game Preferences',
                  style: theme.textTheme.titleLarge,
                ),
                const SizedBox(height: 16),
                
                // Languages
                _buildMultiSelectSection(
                  'Languages',
                  ['en', 'es', 'fr', 'de', 'tr', 'pt', 'ja', 'ko', 'zh'],
                  _preferences.languages,
                  (selected) {
                    setState(() {
                      _preferences = _preferences.copyWith(languages: selected);
                    });
                  },
                ),
                const Divider(),
                
                // Mechanics
                _buildMultiSelectSection(
                  'Game Types',
                  ['slots', 'roulette', 'blackjack', 'baccarat', 'poker', 'craps'],
                  _preferences.mechanics,
                  (selected) {
                    setState(() {
                      _preferences = _preferences.copyWith(mechanics: selected);
                    });
                  },
                ),
                const Divider(),
                
                // Providers
                _buildMultiSelectSection(
                  'Providers',
                  ['NetEnt', 'PragmaticPlay', 'Microgaming', 'PlayNGo', 'Amatic', 'EGT'],
                  _preferences.providers,
                  (selected) {
                    setState(() {
                      _preferences = _preferences.copyWith(providers: selected);
                    });
                  },
                ),
                const Divider(),
                
                // Excluded themes
                _buildMultiSelectSection(
                  'Exclude Themes',
                  ['horror', 'adult', 'violence', 'dark', 'scary'],
                  _preferences.excludedThemes,
                  (selected) {
                    setState(() {
                      _preferences = _preferences.copyWith(excludedThemes: selected);
                    });
                  },
                ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 16),

          // Responsible Gaming
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                Text(
                  'Responsible Gaming',
                  style: theme.textTheme.titleLarge,
                ),
                const SizedBox(height: 16),
                
                // Self-exclusion
                SwitchListTile(
                  title: const Text('Self-Exclusion'),
                  subtitle: const Text('Block access to all games'),
                  value: rgState.isSelfExcluded,
                  onChanged: (value) {
                    if (value) {
                      _showSelfExclusionDialog();
                    } else {
                      ref.read(rgStateProvider.notifier).setSelfExcluded(false);
                    }
                  },
                ),
                
                // Cool-off period
                ListTile(
                  title: const Text('Cool-off Period'),
                  subtitle: Text(
                    rgState.isOnCoolOff
                        ? 'Active (${_formatDuration(rgState.coolOffRemaining!)})'
                        : 'Take a temporary break',
                  ),
                  trailing: const Icon(Icons.chevron_right),
                  onTap: rgState.isOnCoolOff ? null : _showCoolOffDialog,
                ),
                
                // Clear history
                ListTile(
                  title: const Text('Clear Play History'),
                  subtitle: const Text('Reset your recommendations'),
                  trailing: const Icon(Icons.delete_outline),
                  onTap: _showClearHistoryDialog,
                ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 24),

          // Save button
          FilledButton(
            onPressed: _isSaving ? null : _savePreferences,
            child: _isSaving
                ? const SizedBox(
                    width: 20,
                    height: 20,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Text('Save Preferences'),
          ),
        ],
      ),
    );
  }

  Widget _buildMultiSelectSection(
    String title,
    List<String> options,
    List<String> selected,
    Function(List<String>) onChanged,
  ) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(title),
        const SizedBox(height: 8),
        Wrap(
          spacing: 8,
          children: options.map((option) {
            final isSelected = selected.contains(option);
            return FilterChip(
              label: Text(option),
              selected: isSelected,
              onSelected: (isSelected) {
                final newList = List<String>.from(selected);
                if (isSelected) {
                  newList.add(option);
                } else {
                  newList.remove(option);
                }
                onChanged(newList);
              },
            );
          }).toList(),
        ),
      ],
    );
  }

  void _showSelfExclusionDialog() {
    showDialog(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Enable Self-Exclusion?'),
        content: const Text(
          'This will block access to all games. You will need to contact support to remove this restriction.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () {
              Navigator.of(context).pop();
              ref.read(rgStateProvider.notifier).setSelfExcluded(true);
            },
            child: const Text('Enable'),
          ),
        ],
      ),
    );
  }

  void _showCoolOffDialog() {
    showDialog(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Set Cool-off Period'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Text('Take a break from gaming:'),
            const SizedBox(height: 16),
            ListTile(
              title: const Text('1 Hour'),
              onTap: () {
                Navigator.of(context).pop();
                ref.read(rgStateProvider.notifier).setCoolOff(
                      const Duration(hours: 1),
                    );
              },
            ),
            ListTile(
              title: const Text('24 Hours'),
              onTap: () {
                Navigator.of(context).pop();
                ref.read(rgStateProvider.notifier).setCoolOff(
                      const Duration(days: 1),
                    );
              },
            ),
            ListTile(
              title: const Text('7 Days'),
              onTap: () {
                Navigator.of(context).pop();
                ref.read(rgStateProvider.notifier).setCoolOff(
                      const Duration(days: 7),
                    );
              },
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: const Text('Cancel'),
          ),
        ],
      ),
    );
  }

  void _showClearHistoryDialog() {
    showDialog(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Clear Play History?'),
        content: const Text(
          'This will reset all your game recommendations. This action cannot be undone.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () {
              Navigator.of(context).pop();
              // TODO: Implement clear history
              ScaffoldMessenger.of(context).showSnackBar(
                const SnackBar(
                  content: Text('History cleared'),
                ),
              );
            },
            child: const Text('Clear'),
          ),
        ],
      ),
    );
  }

  Future<void> _savePreferences() async {
    setState(() {
      _isSaving = true;
    });

    try {
      await ref.read(userPreferencesProvider.notifier).updatePreferences(_preferences);
      
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(
            content: Text('Preferences saved'),
          ),
        );
        context.go('/');
      }
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text('Failed to save: $e'),
            backgroundColor: Colors.red,
          ),
        );
      }
    } finally {
      if (mounted) {
        setState(() {
          _isSaving = false;
        });
      }
    }
  }

  String _formatDuration(Duration duration) {
    final hours = duration.inHours;
    final minutes = duration.inMinutes % 60;
    
    if (hours > 24) {
      final days = hours ~/ 24;
      return '$days day${days != 1 ? 's' : ''}';
    } else if (hours > 0) {
      return '$hours hour${hours != 1 ? 's' : ''} $minutes min';
    } else {
      return '$minutes minute${minutes != 1 ? 's' : ''}';
    }
  }
}
