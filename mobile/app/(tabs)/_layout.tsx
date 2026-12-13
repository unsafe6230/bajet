import type { ColorValue } from 'react-native';
import { Tabs } from 'expo-router';
import { colors, font } from '../../src/ui/theme';
import { id } from '../../src/i18n/id';
import { AppText } from '../../src/ui/primitives';

function tabIcon(glyph: string) {
  return ({ color, size }: { focused: boolean; color: ColorValue; size: number }) => (
    <AppText style={{ color, fontSize: size }}>{glyph}</AppText>
  );
}

export default function TabsLayout() {
  return (
    <Tabs
      screenOptions={{
        headerShown: false,
        tabBarActiveTintColor: colors.brand,
        tabBarInactiveTintColor: colors.muted,
        tabBarStyle: { borderTopColor: colors.border },
        tabBarLabelStyle: { fontSize: font.small, fontWeight: '600' },
      }}
    >
      <Tabs.Screen
        name="budget"
        options={{ title: id.tabs.budget, tabBarIcon: tabIcon('▤') }}
      />
      <Tabs.Screen
        name="transactions"
        options={{ title: id.tabs.transactions, tabBarIcon: tabIcon('⇄') }}
      />
      <Tabs.Screen
        name="import"
        options={{ title: id.tabs.import, tabBarIcon: tabIcon('↓') }}
      />
      <Tabs.Screen
        name="settings"
        options={{ title: id.tabs.settings, tabBarIcon: tabIcon('⚙') }}
      />
    </Tabs>
  );
}
