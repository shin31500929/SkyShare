import { Platform, Switch, type SwitchProps } from 'react-native';

import { colors } from '../theme/colors';

// Webではオンのときのつまみの色を別のプロパティで渡す（react-native-web 独自・型定義なし）
const webProps = Platform.OS === 'web' ? { activeThumbColor: '#FFFFFF' } : null;

/** アプリの色に合わせたスイッチ */
export function Toggle(props: SwitchProps) {
  return <Switch trackColor={{ false: '#C9CED6', true: colors.primary }} thumbColor="#FFFFFF" {...webProps} {...props} />;
}
