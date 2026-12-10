<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * Everything the app holds about one Destination, whether or not a Contact holds it: the state the send path acts on
*/
class DestinationState implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new DestinationState and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return DestinationState
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): DestinationState {
        return new DestinationState();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channel property value. The Channel of the Destination
     * @return ConsentChannel|null
    */
    public function getChannel(): ?ConsentChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof ConsentChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the confirmation property value. The Confirmation the Destination holds; null when it has none
     * @return ConfirmationResource|null
    */
    public function getConfirmation(): ?ConfirmationResource {
        $val = $this->getBackingStore()->get('confirmation');
        if (is_null($val) || $val instanceof ConfirmationResource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'confirmation'");
    }

    /**
     * Gets the destination property value. The Destination as it is stored: the lower-cased email address, the Telegram user id, or the phone number in E.164
     * @return string|null
    */
    public function getDestination(): ?string {
        $val = $this->getBackingStore()->get('destination');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'destination'");
    }

    /**
     * Gets the engagementTracking property value. The Engagement tracking consent, `default` where none is recorded
     * @return EngagementTrackingConsent|null
    */
    public function getEngagementTracking(): ?EngagementTrackingConsent {
        $val = $this->getBackingStore()->get('engagementTracking');
        if (is_null($val) || $val instanceof EngagementTrackingConsent) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'engagementTracking'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(ConsentChannel::class)),
            'confirmation' => fn(ParseNode $n) => $o->setConfirmation($n->getObjectValue([ConfirmationResource::class, 'createFromDiscriminatorValue'])),
            'destination' => fn(ParseNode $n) => $o->setDestination($n->getStringValue()),
            'engagementTracking' => fn(ParseNode $n) => $o->setEngagementTracking($n->getObjectValue([EngagementTrackingConsent::class, 'createFromDiscriminatorValue'])),
            'suppression' => fn(ParseNode $n) => $o->setSuppression($n->getObjectValue([SuppressionResource::class, 'createFromDiscriminatorValue'])),
            'unsubscribes' => fn(ParseNode $n) => $o->setUnsubscribes($n->getCollectionOfObjectValues([UnsubscribeResource::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the suppression property value. The Suppression that stands; null when none does. A suppressed Destination receives nothing from any surface
     * @return SuppressionResource|null
    */
    public function getSuppression(): ?SuppressionResource {
        $val = $this->getBackingStore()->get('suppression');
        if (is_null($val) || $val instanceof SuppressionResource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'suppression'");
    }

    /**
     * Gets the unsubscribes property value. Every opt-out that stands, by Sending source; empty when there is none
     * @return array<UnsubscribeResource>|null
    */
    public function getUnsubscribes(): ?array {
        $val = $this->getBackingStore()->get('unsubscribes');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, UnsubscribeResource::class);
            /** @var array<UnsubscribeResource>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unsubscribes'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeObjectValue('confirmation', $this->getConfirmation());
        $writer->writeStringValue('destination', $this->getDestination());
        $writer->writeObjectValue('engagementTracking', $this->getEngagementTracking());
        $writer->writeObjectValue('suppression', $this->getSuppression());
        $writer->writeCollectionOfObjectValues('unsubscribes', $this->getUnsubscribes());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the channel property value. The Channel of the Destination
     * @param ConsentChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?ConsentChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the confirmation property value. The Confirmation the Destination holds; null when it has none
     * @param ConfirmationResource|null $value Value to set for the confirmation property.
    */
    public function setConfirmation(?ConfirmationResource $value): void {
        $this->getBackingStore()->set('confirmation', $value);
    }

    /**
     * Sets the destination property value. The Destination as it is stored: the lower-cased email address, the Telegram user id, or the phone number in E.164
     * @param string|null $value Value to set for the destination property.
    */
    public function setDestination(?string $value): void {
        $this->getBackingStore()->set('destination', $value);
    }

    /**
     * Sets the engagementTracking property value. The Engagement tracking consent, `default` where none is recorded
     * @param EngagementTrackingConsent|null $value Value to set for the engagementTracking property.
    */
    public function setEngagementTracking(?EngagementTrackingConsent $value): void {
        $this->getBackingStore()->set('engagementTracking', $value);
    }

    /**
     * Sets the suppression property value. The Suppression that stands; null when none does. A suppressed Destination receives nothing from any surface
     * @param SuppressionResource|null $value Value to set for the suppression property.
    */
    public function setSuppression(?SuppressionResource $value): void {
        $this->getBackingStore()->set('suppression', $value);
    }

    /**
     * Sets the unsubscribes property value. Every opt-out that stands, by Sending source; empty when there is none
     * @param array<UnsubscribeResource>|null $value Value to set for the unsubscribes property.
    */
    public function setUnsubscribes(?array $value): void {
        $this->getBackingStore()->set('unsubscribes', $value);
    }

}
