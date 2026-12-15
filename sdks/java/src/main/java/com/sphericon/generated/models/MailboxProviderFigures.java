package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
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
 * The figures of the email messages sent to one Mailbox provider&apos;s domains (ADR 0185), each ratebeside its denominator as a (numerator, denominator, rate) triple, with no volume floor: a smallrow reads as small. Display only: no limit reads a row. The provider is read when the figuresare read, from where the recipient domain&apos;s mail goes, so a domain not yet looked up is in therow of its own until it is.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class MailboxProviderFigures implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link MailboxProviderFigures} and sets the default values.
     */
    public MailboxProviderFigures() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link MailboxProviderFigures}
     */
    @jakarta.annotation.Nonnull
    public static MailboxProviderFigures createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new MailboxProviderFigures();
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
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
     * Gets the bounced property value. Messages the provider reported bounced, hard, soft or a Sender rejection, over the messages sent
     * @return a {@link RateTriple}
     */
    @jakarta.annotation.Nullable
    public RateTriple getBounced() {
        return this.backingStore.get("bounced");
    }
    /**
     * Gets the clicked property value. Tracked messages a person clicked, over the tracked messages sent (ADR 0120), as the click rate counts them
     * @return a {@link RateTriple}
     */
    @jakarta.annotation.Nullable
    public RateTriple getClicked() {
        return this.backingStore.get("clicked");
    }
    /**
     * Gets the complainedCount property value. Messages a recipient complained about, whatever the provider
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getComplainedCount() {
        return this.backingStore.get("complainedCount");
    }
    /**
     * Gets the complaintRate property value. Complaints over delivered messages; null on the row of a provider that reports no complaints (only Microsoft&apos;s consumer mail and the Yahoo family do), and on the row of the domains not yet looked up, never 0
     * @return a {@link RateTriple}
     */
    @jakarta.annotation.Nullable
    public RateTriple getComplaintRate() {
        return this.backingStore.get("complaintRate");
    }
    /**
     * Gets the delivered property value. Messages the provider reported delivered over the messages sent
     * @return a {@link RateTriple}
     */
    @jakarta.annotation.Nullable
    public RateTriple getDelivered() {
        return this.backingStore.get("delivered");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("bounced", (n) -> { this.setBounced(n.getObjectValue(RateTriple::createFromDiscriminatorValue)); });
        deserializerMap.put("clicked", (n) -> { this.setClicked(n.getObjectValue(RateTriple::createFromDiscriminatorValue)); });
        deserializerMap.put("complainedCount", (n) -> { this.setComplainedCount(n.getIntegerValue()); });
        deserializerMap.put("complaintRate", (n) -> { this.setComplaintRate(n.getObjectValue(RateTriple::createFromDiscriminatorValue)); });
        deserializerMap.put("delivered", (n) -> { this.setDelivered(n.getObjectValue(RateTriple::createFromDiscriminatorValue)); });
        deserializerMap.put("provider", (n) -> { this.setProvider(n.getEnumValue(MailboxProvider::forValue)); });
        deserializerMap.put("unconfirmedCount", (n) -> { this.setUnconfirmedCount(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the provider property value. The Mailbox provider; null on the row of the domains not yet looked up (and of the messages whose address an Erasure cleared)
     * @return a {@link MailboxProvider}
     */
    @jakarta.annotation.Nullable
    public MailboxProvider getProvider() {
        return this.backingStore.get("provider");
    }
    /**
     * Gets the unconfirmedCount property value. Messages handed to the provider whose answer never came (ADR 0245), beside the ones sent: in no rate, as no delivery or bounce of them is known
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getUnconfirmedCount() {
        return this.backingStore.get("unconfirmedCount");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("bounced", this.getBounced());
        writer.writeObjectValue("clicked", this.getClicked());
        writer.writeIntegerValue("complainedCount", this.getComplainedCount());
        writer.writeObjectValue("complaintRate", this.getComplaintRate());
        writer.writeObjectValue("delivered", this.getDelivered());
        writer.writeEnumValue("provider", this.getProvider());
        writer.writeIntegerValue("unconfirmedCount", this.getUnconfirmedCount());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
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
     * Sets the bounced property value. Messages the provider reported bounced, hard, soft or a Sender rejection, over the messages sent
     * @param value Value to set for the bounced property.
     */
    public void setBounced(@jakarta.annotation.Nullable final RateTriple value) {
        this.backingStore.set("bounced", value);
    }
    /**
     * Sets the clicked property value. Tracked messages a person clicked, over the tracked messages sent (ADR 0120), as the click rate counts them
     * @param value Value to set for the clicked property.
     */
    public void setClicked(@jakarta.annotation.Nullable final RateTriple value) {
        this.backingStore.set("clicked", value);
    }
    /**
     * Sets the complainedCount property value. Messages a recipient complained about, whatever the provider
     * @param value Value to set for the complainedCount property.
     */
    public void setComplainedCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("complainedCount", value);
    }
    /**
     * Sets the complaintRate property value. Complaints over delivered messages; null on the row of a provider that reports no complaints (only Microsoft&apos;s consumer mail and the Yahoo family do), and on the row of the domains not yet looked up, never 0
     * @param value Value to set for the complaintRate property.
     */
    public void setComplaintRate(@jakarta.annotation.Nullable final RateTriple value) {
        this.backingStore.set("complaintRate", value);
    }
    /**
     * Sets the delivered property value. Messages the provider reported delivered over the messages sent
     * @param value Value to set for the delivered property.
     */
    public void setDelivered(@jakarta.annotation.Nullable final RateTriple value) {
        this.backingStore.set("delivered", value);
    }
    /**
     * Sets the provider property value. The Mailbox provider; null on the row of the domains not yet looked up (and of the messages whose address an Erasure cleared)
     * @param value Value to set for the provider property.
     */
    public void setProvider(@jakarta.annotation.Nullable final MailboxProvider value) {
        this.backingStore.set("provider", value);
    }
    /**
     * Sets the unconfirmedCount property value. Messages handed to the provider whose answer never came (ADR 0245), beside the ones sent: in no rate, as no delivery or bounce of them is known
     * @param value Value to set for the unconfirmedCount property.
     */
    public void setUnconfirmedCount(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("unconfirmedCount", value);
    }
}
