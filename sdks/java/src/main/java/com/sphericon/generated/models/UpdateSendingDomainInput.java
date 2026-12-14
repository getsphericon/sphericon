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
 * Change a Sending domain. The domain name is immutable; changing the selector moves the DKIMrecord, so the domain becomes unverified until the new record is published. The app has nosuch edit yet, so this body is /api&apos;s own.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class UpdateSendingDomainInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link UpdateSendingDomainInput} and sets the default values.
     */
    public UpdateSendingDomainInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link UpdateSendingDomainInput}
     */
    @jakarta.annotation.Nonnull
    public static UpdateSendingDomainInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new UpdateSendingDomainInput();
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
     * Gets the defaultReplyTo property value. New default `Reply-To`: one bare address; `null` clears it. Changing it does not unverify the domain (ADR 0257).
     * @return a {@link EmailAddress}
     */
    @jakarta.annotation.Nullable
    public EmailAddress getDefaultReplyTo() {
        return this.backingStore.get("defaultReplyTo");
    }
    /**
     * Gets the dkimSelector property value. New DKIM selector
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDkimSelector() {
        return this.backingStore.get("dkimSelector");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("defaultReplyTo", (n) -> { this.setDefaultReplyTo(n.getObjectValue(EmailAddress::createFromDiscriminatorValue)); });
        deserializerMap.put("dkimSelector", (n) -> { this.setDkimSelector(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("defaultReplyTo", this.getDefaultReplyTo());
        writer.writeStringValue("dkimSelector", this.getDkimSelector());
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
     * Sets the defaultReplyTo property value. New default `Reply-To`: one bare address; `null` clears it. Changing it does not unverify the domain (ADR 0257).
     * @param value Value to set for the defaultReplyTo property.
     */
    public void setDefaultReplyTo(@jakarta.annotation.Nullable final EmailAddress value) {
        this.backingStore.set("defaultReplyTo", value);
    }
    /**
     * Sets the dkimSelector property value. New DKIM selector
     * @param value Value to set for the dkimSelector property.
     */
    public void setDkimSelector(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("dkimSelector", value);
    }
}
