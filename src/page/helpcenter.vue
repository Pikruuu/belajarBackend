<template>
    <div class="content-HC">
        <h1 class="helo-HC">Hello, how can we help?</h1>

        <div class="input-HC">
            <input class="kolom-HC" type="text" placeholder="Ask question..." />
            <button class="button-HC">Search</button>
        </div>

        <div class="kolom-CS">
            <h2>Service Center</h2>
            <div class="list-cs">
                <button class="icon-cs">
                    <img src="../gaya/aset/guide-HC.png" />
                    <p>User Guide</p>
                </button>

                <button class="icon-cs">
                    <img src="../gaya/aset/call-HC.png" />
                    <p>Call Service</p>
                </button>

                <div class="icon-cs">
                    <img src="../gaya/aset/clock-HC.png" />
                    <p>08:00-18:00</p>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup>
    import '../gaya/helpcenter.scss'
</script>