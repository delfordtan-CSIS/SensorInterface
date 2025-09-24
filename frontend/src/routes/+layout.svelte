<script>
  import "../app.css";
  import { page } from "$app/state";
  import favicon from "$lib/assets/favicon.svg";
  import {
    Navbar,
    NavBrand,
    NavLi,
    NavUl,
    NavHamburger,
  } from "flowbite-svelte";
  import logo from "../lib/assets/SumitomoLogoTrans.png";
  let { children } = $props();
  let activeUrl = $derived(page.url.pathname);
  let activeClass = "md:text-black md:border-black md:bg-white   ";
  let nonActiveClass = "md:hover:text-black";
</script>
<div class="h-screen box-border">
  <Navbar
    class="relative bg-blue-700 dark:bg-sky-900  items-center  mx-auto flex  px-auto w-full h-20"
    fluid
  >
    <NavBrand href="/">
      <span class=" row-start-1 text-xl font-semibold text-white">Home</span>
    </NavBrand>

    <!-- Absolutely centered brand/logo (center of the WINDOW) -->
    <div
      class="pointer-events-none absolute inset-y-0 left-1/2 -translate-x-1/2 flex items-center"
    >
      <!-- put your image/text here -->
      <img
        src={logo}
        alt="Sumitomo Drive Technologies"
        class="h-auto md:h-1/2 md:w-auto"
      />
      <!-- 
      <img class="h-auto max-w-1/4" src={logo} alt="logo" /> -->
      <!-- or text: <span class="text-white text-2xl font-bold">Sumitomo Drive Technologies</span> -->
    </div>

    <NavHamburger class="text-white hover:text-black  " />
    <NavUl
      {activeUrl}
      classes={{ active: activeClass, nonActive: nonActiveClass }}
      class=""
    >
      <NavLi class="text-amber-50 text-xl " href="/test/selectMotor">Testing</NavLi>
      <NavLi class="text-amber-50 text-xl mx-5" href="/report">Report</NavLi>
      <NavLi class="text-amber-50 text-xl " href="/settings">Settings</NavLi>
    </NavUl>
  </Navbar>

  <div class="flex justify-center align-middle h-[calc(100vh-80px)]">
    
    <!-- <h1 class="flex-1 border-2 text-center">Hey</h1> -->
    {@render children?.()}
  </div>
</div>
