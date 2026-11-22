// frontend/App.tsx

import React from 'react';
import { SafeAreaView, StyleSheet } from 'react-native';
import { SkyCaptureFlowScreen } from './src/features/sky-capture/screens/SkyCaputreFlowScreen.tsx';

export default function App() {
  return (
    <SafeAreaView style={styles.container}>
      <SkyCaptureFlowScreen
        apiBaseUrl="https://example.com/api"
        onPostCompleted={(postId) => {
          console.log('投稿完了:', postId);
        }}
      />
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#000000',
  },
});