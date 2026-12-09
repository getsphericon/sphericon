<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The style of an email message (ADR 0218): its colors, fonts and button radius, the Brand kit'smessage fields copied when the message is authored and changed for that message alone, held tothe Brand kit's rules. A write without one takes the Workspace's Brand kit. Every field isrequired.
*/
class MessageStyle implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new MessageStyle and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return MessageStyle
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): MessageStyle {
        return new MessageStyle();
    }

    /**
     * Gets the accentColor property value. Color of buttons and links, `#rrggbb`
     * @return string|null
    */
    public function getAccentColor(): ?string {
        $val = $this->getBackingStore()->get('accentColor');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'accentColor'");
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
     * Gets the backgroundColor property value. Color behind the message, `#rrggbb`
     * @return string|null
    */
    public function getBackgroundColor(): ?string {
        $val = $this->getBackingStore()->get('backgroundColor');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'backgroundColor'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the bodyFont property value. Font of body text: a CSS font-family list of web-safe families
     * @return string|null
    */
    public function getBodyFont(): ?string {
        $val = $this->getBackingStore()->get('bodyFont');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'bodyFont'");
    }

    /**
     * Gets the buttonRadius property value. Corner radius of a button in pixels, 0 to 32
     * @return int|null
    */
    public function getButtonRadius(): ?int {
        $val = $this->getBackingStore()->get('buttonRadius');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'buttonRadius'");
    }

    /**
     * Gets the buttonTextColor property value. Color of the text on a button, `#rrggbb`
     * @return string|null
    */
    public function getButtonTextColor(): ?string {
        $val = $this->getBackingStore()->get('buttonTextColor');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'buttonTextColor'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'accentColor' => fn(ParseNode $n) => $o->setAccentColor($n->getStringValue()),
            'backgroundColor' => fn(ParseNode $n) => $o->setBackgroundColor($n->getStringValue()),
            'bodyFont' => fn(ParseNode $n) => $o->setBodyFont($n->getStringValue()),
            'buttonRadius' => fn(ParseNode $n) => $o->setButtonRadius($n->getIntegerValue()),
            'buttonTextColor' => fn(ParseNode $n) => $o->setButtonTextColor($n->getStringValue()),
            'headingFont' => fn(ParseNode $n) => $o->setHeadingFont($n->getStringValue()),
            'textColor' => fn(ParseNode $n) => $o->setTextColor($n->getStringValue()),
        ];
    }

    /**
     * Gets the headingFont property value. Font of headings: a CSS font-family list of web-safe families
     * @return string|null
    */
    public function getHeadingFont(): ?string {
        $val = $this->getBackingStore()->get('headingFont');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'headingFont'");
    }

    /**
     * Gets the textColor property value. Color of text, `#rrggbb`
     * @return string|null
    */
    public function getTextColor(): ?string {
        $val = $this->getBackingStore()->get('textColor');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'textColor'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('accentColor', $this->getAccentColor());
        $writer->writeStringValue('backgroundColor', $this->getBackgroundColor());
        $writer->writeStringValue('bodyFont', $this->getBodyFont());
        $writer->writeIntegerValue('buttonRadius', $this->getButtonRadius());
        $writer->writeStringValue('buttonTextColor', $this->getButtonTextColor());
        $writer->writeStringValue('headingFont', $this->getHeadingFont());
        $writer->writeStringValue('textColor', $this->getTextColor());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the accentColor property value. Color of buttons and links, `#rrggbb`
     * @param string|null $value Value to set for the accentColor property.
    */
    public function setAccentColor(?string $value): void {
        $this->getBackingStore()->set('accentColor', $value);
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the backgroundColor property value. Color behind the message, `#rrggbb`
     * @param string|null $value Value to set for the backgroundColor property.
    */
    public function setBackgroundColor(?string $value): void {
        $this->getBackingStore()->set('backgroundColor', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the bodyFont property value. Font of body text: a CSS font-family list of web-safe families
     * @param string|null $value Value to set for the bodyFont property.
    */
    public function setBodyFont(?string $value): void {
        $this->getBackingStore()->set('bodyFont', $value);
    }

    /**
     * Sets the buttonRadius property value. Corner radius of a button in pixels, 0 to 32
     * @param int|null $value Value to set for the buttonRadius property.
    */
    public function setButtonRadius(?int $value): void {
        $this->getBackingStore()->set('buttonRadius', $value);
    }

    /**
     * Sets the buttonTextColor property value. Color of the text on a button, `#rrggbb`
     * @param string|null $value Value to set for the buttonTextColor property.
    */
    public function setButtonTextColor(?string $value): void {
        $this->getBackingStore()->set('buttonTextColor', $value);
    }

    /**
     * Sets the headingFont property value. Font of headings: a CSS font-family list of web-safe families
     * @param string|null $value Value to set for the headingFont property.
    */
    public function setHeadingFont(?string $value): void {
        $this->getBackingStore()->set('headingFont', $value);
    }

    /**
     * Sets the textColor property value. Color of text, `#rrggbb`
     * @param string|null $value Value to set for the textColor property.
    */
    public function setTextColor(?string $value): void {
        $this->getBackingStore()->set('textColor', $value);
    }

}
