<script lang="ts">
	import { CloseStreamClientConnection } from '$lib/webrtc/stream/client_stream_hook';
	import { videoJitter, videoContentHint, VIDEO_CONTENT_HINTS} from '$lib/webrtc/stream/stream_config.svelte';
	import {consumingStream } from '$lib/webrtc/stream/stream_signal_hook.svelte';
	import { _ } from 'svelte-i18n';
	
	function connectToStream() {
		consumingStream.value = true;
	}

	function closeStream() {
		CloseStreamClientConnection()
	}
	
</script>

<div class="grid md:grid-cols-4 grid-cols-1 gap-10">
	{#if consumingStream.value}
	<button class="md:col-span-4 btn btn-primary btn-outline" onclick={closeStream}>
		{$_('close-stream')}
	</button>
	
	{:else}

	<section class="flex flex-col">
    	<div class="flex flex-row-reverse items-center gap-2">
    		<label
    			id="label-config-video-jitter"
    			for="config-video-jitter"
    			class="font-semibold text-white">{$_('config-video-jitter')}</label
    		>
    		<input
    			id="config-video-jitter"
    			type="number"
    			min="0"
    			class="input input-primary"
                bind:value={videoJitter.value}
    		/>
    	</div>
    	<div class="flex flex-row-reverse items-center gap-2">
    		<label
    			id="label-config-video-hint"
    			for="config-video-hint"
    			class="font-semibold text-white">{$_('config-video-hint')}</label
    		>
    		<select
    			id="config-video-hint"
    			class="select select-primary"
    			bind:value={videoContentHint.value}
    		>
                {#each Object.entries(VIDEO_CONTENT_HINTS) as [hintName, hint]}
                    <option value={hint}>{hintName}</option>
                {/each}
            </select>
    	</div>
	</section>
	
	<button class="md:col-span-2 btn btn-primary" onclick={connectToStream}>
		{$_('connect-to-stream')}</button>
		
	{/if}
</div>

