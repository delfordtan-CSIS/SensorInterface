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
  let activeClass = "md:text-black md:border-black md:bg-white  ";
  let nonActiveClass = "";
</script>

<Navbar
  class="bg-blue-700 dark:bg-sky-900  items-center  mx-auto flex  px-auto w-full"
  fluid
>
  <NavBrand href="/">
    <span class=" text-xl font-semibold text-white">Home</span>

  </NavBrand>
  <img class="h-auto max-w-1/4" src={logo} alt="logo" />
  <NavHamburger class="text-white hover:text-black  " />
  <NavUl
    {activeUrl}
    classes={{ active: activeClass, nonActive: nonActiveClass }}
    class=""
  >
    <NavLi class="text-amber-50" href="/test">Start Test</NavLi>
    <NavLi class="text-amber-50" href="/report">Report</NavLi>
    <NavLi class="text-amber-50" href="/settings">Settings</NavLi>
  </NavUl>
</Navbar>

{@render children?.()}

<style>
</style>
