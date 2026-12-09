package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Add a Sending domain; mints the DKIM keypair and returns the DNS records to publish.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CreateSendingDomainInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CreateSendingDomainInput} and sets the default values.
     */
    public CreateSendingDomainInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CreateSendingDomainInput}
     */
    @jakarta.annotation.Nonnull
    public static CreateSendingDomainInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CreateSendingDomainInput();
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the dkimSelector property value. DKIM selector; defaults to &quot;sphericon&quot; when omitted
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDkimSelector() {
        return this.backingStore.get("dkimSelector");
    }
    /**
     * Gets the domain property value. The domain to authenticate, e.g. &quot;mail.acme.com&quot; (normalized to lowercase ASCII)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDomain() {
        return this.backingStore.get("domain");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("dkimSelector", (n) -> { this.setDkimSelector(n.getStringValue()); });
        deserializerMap.put("domain", (n) -> { this.setDomain(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("dkimSelector", this.getDkimSelector());
        writer.writeStringValue("domain", this.getDomain());
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the dkimSelector property value. DKIM selector; defaults to &quot;sphericon&quot; when omitted
     * @param value Value to set for the dkimSelector property.
     */
    public void setDkimSelector(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("dkimSelector", value);
    }
    /**
     * Sets the domain property value. The domain to authenticate, e.g. &quot;mail.acme.com&quot; (normalized to lowercase ASCII)
     * @param value Value to set for the domain property.
     */
    public void setDomain(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("domain", value);
    }
}
